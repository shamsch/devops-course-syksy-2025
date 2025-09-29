FROM clojure:openjdk-11-lein

WORKDIR /app

COPY project.clj .
RUN lein deps

COPY src/ src/

RUN lein uberjar

EXPOSE 3000

CMD ["java", "-jar", "target/uberjar/storage-0.1.0-SNAPSHOT-standalone.jar"]