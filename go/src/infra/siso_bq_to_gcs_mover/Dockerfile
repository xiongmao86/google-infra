FROM maven:4.0.0-rc-4-eclipse-temurin-17-noble AS builder
WORKDIR /app
COPY pom.xml .
COPY src src/
RUN mvn clean install -Dexec.mainClass=com.google.chrome.build.bottleneckdetector.gcptogcsmigrator.GcpToGcsMigratorFlexTemplateKt -Pdataflow-runner

FROM gcr.io/google.com/cloudsdktool/google-cloud-cli:stable
ENV FLEX_TEMPLATE_JAVA_CLASSPATH=/template/*
ENV FLEX_TEMPLATE_JAVA_MAIN_CLASS=com.google.chrome.build.bottleneckdetector.gcptogcsmigrator.GcpToGcsMigratorFlexTemplateKt
RUN gcloud storage cp gcp-to-gcs-migrator-flex.json gs://chrome-siso-logs/siso-step-logs/Flex/template/gcp-to-gcs-migrator-flex.json

FROM gcr.io/dataflow-templates-base/java17-template-launcher-base:latest
ENV FLEX_TEMPLATE_JAVA_CLASSPATH=/template/*
ENV FLEX_TEMPLATE_JAVA_MAIN_CLASS=com.google.chrome.build.bottleneckdetector.gcptogcsmigrator.GcpToGcsMigratorFlexTemplateKt
COPY --from=builder /app/target/gcp-to-gcs-migrator-bundled-0.1.jar /template/