-- Collect individual active state DUT assets from Nlyte BigQuery instance
-- Specifically, look for active assets created from materials given the
-- material_ids parameter, associate these assets to their W-shelf chassis
-- (created from material ID 26095) and cabinet mountings, and return
-- UFS-style information.

-- DUT Host mapping: Front facting assets are 1 to {number of shelves} * 2,
--   Back facing assets are {number of shelves} * 2 + 1 to {number of shelves} * 4
--   Assets are counted Front to Back, bottom to top, left to right.
CREATE TEMP FUNCTION DutHostNumber(
  AssetFace STRING, ShelfIndex INT64, ChassisColumn INT64, TotalShelves INT64)
RETURNS INT64
AS (
  IF(AssetFace = 'Back', TotalShelves * 2, 0)
  + ShelfIndex * 2
  - IF(ChassisColumn < 4, 1, 0)
);

WITH
  Assets AS (
    SELECT
      Asset.AssetID,
      Asset.Tag,
      Asset.AssetName,
      Asset.SerialNumber,
      Asset.MaterialID,
      Asset.CabinetAssetID,
      Asset.GridReferenceRow AS Row,
      Asset.GridReferenceColumn AS Rack,
      AssetMounting.CabinetUNumber AS ChassisShelf,
      Orientation.Detail AS Face
    FROM nlyte-tng-prod.nlyte.dbo_Asset AS Asset
    LEFT JOIN nlyte-tng-prod.nlyte.dbo_vwAssetMounting AS AssetMounting
      ON Asset.AssetID = AssetMounting.MountedAssetID
    LEFT JOIN nlyte-tng-prod.nlyte.dbo_Orientation AS Orientation
      USING (OrientationID)
    WHERE
      MaterialID IN (25144, 25157, 25206, 25159, 26199)  -- DUT STD, Labstation (Chromebox), Servos
      AND RecordStatus = 2  -- Active
  ),
  Cabinets AS (
    SELECT DISTINCT CabinetAssetID, FROM Assets
  ),
  CabinetShelves AS (
    SELECT
      ChassisAsset.AssetID,
      Cabinets.CabinetAssetID,
      RANK()
        OVER (PARTITION BY UMounting.CabinetAssetID ORDER BY UMounting.CabinetUNumber ASC)
        AS ShelfIndex
    FROM Cabinets
    INNER JOIN nlyte-tng-prod.nlyte.dbo_vwUMounting AS UMounting
      USING (CabinetAssetID)
    INNER JOIN nlyte-tng-prod.nlyte.dbo_Asset AS ChassisAsset
      USING (UMountingID)
    WHERE ChassisAsset.MaterialID = 26095  -- Enconnex W-Shelf
  ),
  CabinetShelfCounts AS (
    SELECT
      CabinetAssetID,
      COUNT(*) AS TotalShelves
    FROM CabinetShelves
    GROUP BY CabinetAssetID
  ),
  LabstationHostMapping AS (
    -- 56 DUT layout, 2 labstations per shelf, shelves 1, 5, 8, and 12
    SELECT 14 AS TotalShelves, 1 AS ShelfIndex, 1 AS HostNumberOffset
    UNION ALL
    SELECT 14 AS TotalShelves, 5 AS ShelfIndex, 2 AS HostNumberOffset
    UNION ALL
    SELECT 14 AS TotalShelves, 8 AS ShelfIndex, 3 AS HostNumberOffset
    UNION ALL
    SELECT 14 AS TotalShelves, 12 AS ShelfIndex, 4 AS HostNumberOffset
    UNION ALL
    -- 40 DUT layout, 1 labstation per shelf, shelves 3, 2, 9, and 8
    SELECT 10 AS TotalShelves, 3 AS ShelfIndex, 1 AS HostNumberOffset
    UNION ALL
    SELECT 10 AS TotalShelves, 2 AS ShelfIndex, 2 AS HostNumberOffset
    UNION ALL
    SELECT 10 AS TotalShelves, 9 AS ShelfIndex, 3 AS HostNumberOffset
    UNION ALL
    SELECT 10 AS TotalShelves, 8 AS ShelfIndex, 4 AS HostNumberOffset
  )
SELECT
  Assets.AssetID AS ID,
  Assets.Tag,
  Assets.AssetName AS Name,
  Assets.SerialNumber,
  (
    CASE
      WHEN Assets.MaterialID = 25144 THEN 'dut'
      WHEN Assets.MaterialID = 25157 THEN 'labstation'
      WHEN Assets.MaterialID IN (25206, 25159, 26199) THEN 'servo'
      ELSE 'unknown'
      END) AS Type,
  FORMAT('%02d', SAFE_CAST(Assets.Row AS INT)) AS Row,
  FORMAT('%02d-%02d', SAFE_CAST(Assets.Row AS INT), SAFE_CAST(Assets.Rack AS INT)) AS Rack,
  (
    CASE
      WHEN Assets.MaterialID IN (25144, 25206, 25159, 26199)
        THEN
          DutHostNumber(
            Assets.Face,
            CabinetShelves.ShelfIndex,
            ChassisMountedAssetMap.ColumnPosition,
            CabinetShelfCounts.TotalShelves)
      WHEN Assets.MaterialID = 25157
        THEN
          (LabstationHostMapping.HostNumberOffset * 2)
          - IF(ChassisMountedAssetMap.ColumnPosition < 8, 1, 0)
      ELSE NULL
      END) AS HostNumber,
  CustomFieldModel.DataValueString AS Model,
  CustomFieldBoard.DataValueString AS Board,
  CustomFieldZone.DataValueString AS Zone
FROM Assets
INNER JOIN nlyte-tng-prod.nlyte.dbo_ChassisMountedAssetMap AS ChassisMountedAssetMap
  ON Assets.AssetID = ChassisMountedAssetMap.MountedAssetID
LEFT JOIN CabinetShelves
  ON
    ChassisMountedAssetMap.ChassisAssetID = CabinetShelves.AssetID
LEFT JOIN CabinetShelfCounts
  ON CabinetShelves.CabinetAssetID = CabinetShelfCounts.CabinetAssetID
LEFT JOIN LabstationHostMapping
  ON
    CabinetShelfCounts.TotalShelves = LabstationHostMapping.TotalShelves
    AND CabinetShelves.ShelfIndex = LabstationHostMapping.ShelfIndex
LEFT JOIN `nlyte-tng-prod.nlyte.dbo_vwAssetCustomField` AS CustomFieldModel
  ON
    Assets.AssetID = CustomFieldModel.AssetID
    AND CustomFieldModel.DataLabel = 'Model'
LEFT JOIN `nlyte-tng-prod.nlyte.dbo_vwAssetCustomField` AS CustomFieldBoard
  ON
    Assets.AssetID = CustomFieldBoard.AssetID
    AND CustomFieldBoard.DataLabel = 'Board'
LEFT JOIN `nlyte-tng-prod.nlyte.dbo_vwAssetCustomField` AS CustomFieldZone
  ON
    Assets.CabinetAssetID = CustomFieldZone.AssetID
    AND CustomFieldZone.DataLabel = 'Zone'
