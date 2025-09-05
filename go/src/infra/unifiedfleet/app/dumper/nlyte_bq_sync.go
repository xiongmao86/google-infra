// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
	"go.chromium.org/luci/gae/service/datastore"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	"go.chromium.org/infra/unifiedfleet/app/controller"
	"go.chromium.org/infra/unifiedfleet/app/model/registration"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

const (
	// Nlyte "DUT STD" Material ID
	nlyteMaterialIDChromeOSAsset = 25144
)

var (
	//go:embed nlyte_bq_sync.sql
	nlyteQueryGetMountedDuts string
)

type assetResult struct {
	ID                     int
	Type                   string
	Tag, Serial, Row, Rack bigquery.NullString
	HostNumber             int
	Model, Board, Zone     bigquery.NullString
}

func (a assetResult) toAssetProto() (*ufspb.Asset, error) {
	var merr []error

	if !a.Tag.Valid {
		merr = append(merr, errors.New("missing asset tag"))
		return nil, errors.Join(merr...)
	}
	if !a.Zone.Valid {
		merr = append(merr, errors.New("missing zone"))
		return nil, errors.Join(merr...)
	}
	zoneString := strings.ToUpper(a.Zone.StringVal)
	if !strings.HasPrefix(zoneString, "ZONE_") {
		zoneString = fmt.Sprintf("ZONE_%s", zoneString)
	}
	zoneInt, ok := ufspb.Zone_value[zoneString]
	if !ok {
		merr = append(merr, errors.New(fmt.Sprintf("unknown zone %q", zoneString)))
	}
	typeInt, ok := ufspb.AssetType_value[strings.ToUpper(a.Type)]
	if !ok {
		merr = append(merr, errors.New(fmt.Sprintf("unknown asset type %q", a.Type)))
	}

	asset := &ufspb.Asset{
		Name: a.Tag.StringVal,
		Type: ufspb.AssetType(typeInt),
		Info: &ufspb.AssetInfo{
			AssetTag: a.Tag.StringVal,
		},
		Location: &ufspb.Location{
			Zone:     ufspb.Zone(zoneInt),
			Position: strconv.Itoa(a.HostNumber),
		},
	}
	if a.Row.Valid {
		asset.Location.Row = a.Row.StringVal
	}
	if a.Rack.Valid {
		asset.Location.Rack = a.Rack.StringVal
	}
	if a.Model.Valid {
		asset.Info.Model = a.Model.StringVal
		asset.Model = a.Model.StringVal
	}
	if a.Board.Valid {
		asset.Info.BuildTarget = a.Board.StringVal
	}
	if a.Serial.Valid {
		asset.Info.SerialNumber = a.Serial.StringVal
	}
	return asset, errors.Join(merr...)
}

func fetchNlyteBigQueryData(ctx context.Context) (rErr error) {
	logging.Debugf(ctx, "Entering Nlyte Sync")
	defer logging.Debugf(ctx, "Exiting Nlyte sync")
	defer func() {
		fetchNlyteBigQueryDataTick.Add(ctx, 1, rErr == nil)
	}()
	logging.Infof(ctx, "Setting namespce as OS")
	ctx, err := util.SetupDatastoreNamespace(ctx, util.OSNamespace)
	if err != nil {
		return errors.Fmt("setting DataStore namespace: %w", err)
	}
	client, err := bigquery.NewClient(ctx, "nlyte-tng-prod")
	if err != nil {
		return fmt.Errorf("bigquery.NewClient: %w", err)
	}
	defer client.Close()

	// Location must match that of the dataset(s) referenced in the query.
	client.Location = "US"
	q := client.Query(nlyteQueryGetMountedDuts)
	q.Parameters = []bigquery.QueryParameter{
		{
			Name:  "material_ids",
			Value: []int{nlyteMaterialIDChromeOSAsset},
		},
	}
	it, err := q.Read(ctx)
	if err != nil {
		return errors.Fmt("executing nlyte query: %w", err)
	}

	var merr []error

	// Use sync.Map to ensure we don't have a data race while writing
	nlyteAssetMap := &sync.Map{}
	err = parallel.WorkPool(16, func(c chan<- func() error) {
		for {
			var row assetResult
			if err := it.Next(&row); err != nil {
				if errors.Is(err, iterator.Done) {
					break
				}
				logging.Errorf(ctx, "Unable to get results for Nlyte asset ID %d: %s", row.ID, err)
				c <- func() error {
					return errors.Fmt("reading nlyte query results: %w", err)
				}
				continue
			}
			logging.Debugf(ctx, "Nlyte sync attempt got data: %+v", row)
			c <- func() error {
				na, err := row.toAssetProto()
				if err != nil {
					return err
				}
				nlyteAssetMap.Store(row.Tag.StringVal, struct{}{})
				return nlyteUpcertAsset(ctx, na)
			}

		}
	})
	if err != nil {
		merr = append(merr, errors.Fmt("upcerting Nlyte assets: %w", err))
	}

	var token string
	transactionFunc := func(ctx context.Context) error {
		var page []*ufspb.Asset
		var err error
		// Limit results to 100 per query to allow room in the transaction to both read and modify entries without hitting the transaction touch limit
		page, token, err = registration.ListNlyteAssets(ctx, 100, token, nil, true)
		if err != nil {
			return err
		}
		for _, v := range page {
			if _, ok := nlyteAssetMap.Load(v.Name); !ok {
				// UFS stored asset was not in the query results
				logging.Debugf(ctx, "Removing stale UFS asset %q", v.Name)
				err = controller.DeleteNlyteAsset(ctx, v.Name)
				if err != nil {
					logging.Errorf(ctx, "Unable to remove stale UFS asset %q: %s", v.Name, err)
					merr = append(merr, errors.Fmt("removing stale asset: %w", err))
				}
			}
		}
		return nil
	}
	for {
		if err := datastore.RunInTransaction(ctx, transactionFunc, nil); err != nil {
			merr = append(merr, errors.Fmt("listing Nlyte assets: %w", err))
		}
		if token == "" {
			break
		}
	}

	return errors.Join(merr...)
}

// Create a new nlyte asset Kind if one does not exist, otherwise update an existing nlyte asset Kind.
func nlyteUpcertAsset(ctx context.Context, nlyteAsset *ufspb.Asset) error {
	ufsAsset, err := controller.GetNlyteAsset(ctx, nlyteAsset.Name)
	if err == nil {
		logging.Debugf(ctx, "Nlyte kind asset %q found", nlyteAsset.Name)
		if isUpToDate(ufsAsset, nlyteAsset) {
			logging.Debugf(ctx, "Nlyte kind asset %q is up to date", nlyteAsset.Name)
		} else {
			logging.Debugf(ctx, "Nlyte kind asset %q is out of date, updating", nlyteAsset.Name)
			_, err = controller.UpdateNlyteAsset(ctx, nlyteAsset, nil)
		}
	} else if util.IsNotFoundError(err) {
		logging.Debugf(ctx, "Unable to find nlye kind asset %q, creating", nlyteAsset.Name)
		_, err = controller.NlyteAssetRegistration(ctx, nlyteAsset)
	}
	if err != nil {
		logging.Errorf(ctx, "Unable to upscert Nlyte asset %q: %s", nlyteAsset.Name, err)
	}
	return err
}

func isUpToDate(a *ufspb.Asset, b *ufspb.Asset) bool {
	// We can't just do a straight compare with proto.Equals as UFS will change fields like
	// last update time as part of normal operations.
	isUpToDate := true

	isUpToDate = isUpToDate && (a.Name == b.Name)
	isUpToDate = isUpToDate && (a.GetInfo().GetAssetTag() == b.GetInfo().GetAssetTag())
	isUpToDate = isUpToDate && (a.GetInfo().GetSerialNumber() == b.GetInfo().GetSerialNumber())
	isUpToDate = isUpToDate && (a.Type == b.Type)
	isUpToDate = isUpToDate && (a.Model == b.Model)
	isUpToDate = isUpToDate && (a.GetInfo().GetBuildTarget() == b.GetInfo().GetBuildTarget())
	isUpToDate = isUpToDate && (a.GetLocation().GetZone() == b.GetLocation().GetZone())
	isUpToDate = isUpToDate && (a.GetLocation().GetRow() == b.GetLocation().GetRow())
	isUpToDate = isUpToDate && (a.GetLocation().GetRack() == b.GetLocation().GetRack())
	isUpToDate = isUpToDate && (a.GetLocation().GetPosition() == b.GetLocation().GetPosition())

	return isUpToDate
}
