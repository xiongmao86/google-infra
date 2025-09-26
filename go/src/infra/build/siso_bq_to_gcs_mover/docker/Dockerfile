FROM gcr.io/dataflow-templates-base/go-template-launcher-base
ARG WORKDIR=/dataflow/template
RUN mkdir -p ${WORKDIR}
COPY sisomigrator ${WORKDIR}/sisomigrator

ENV FLEX_TEMPLATE_GO_BINARY="${WORKDIR}/sisomigrator"

ENTRYPOINT ["/opt/google/dataflow/go_template_launcher"]