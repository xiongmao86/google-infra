FROM gcr.io/dataflow-templates-base/python312-template-launcher-base

ENV FLEX_TEMPLATE_PYTHON_REQUIREMENTS_FILE="/sisobqtogcsmover/requirements.txt"
ENV FLEX_TEMPLATE_PYTHON_PY_FILE="/sisobqtogcsmover/sisobqtogcsmover.py"

COPY sisobqtogcsmover.py /sisobqtogcsmover/sisobqtogcsmover.py
COPY requirements.txt /sisobqtogcsmover/requirements.txt

RUN apt-get update \
    && apt-get install -y libffi-dev git \
    && rm -rf /var/lib/apt/lists/* \
    && pip install --no-cache-dir --upgrade pip \
    && pip install --no-cache-dir -r $FLEX_TEMPLATE_PYTHON_REQUIREMENTS_FILE \
    && pip download --no-cache-dir --dest /tmp/dataflow-requirements-cache -r $FLEX_TEMPLATE_PYTHON_REQUIREMENTS_FILE

ENTRYPOINT ["/opt/google/dataflow/python_template_launcher"]