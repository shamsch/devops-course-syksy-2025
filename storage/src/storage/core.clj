(ns storage.core
  (:require [ring.adapter.jetty :as jetty]
            [compojure.core :refer [defroutes GET POST]]
            [compojure.route :as route]
            [ring.middleware.defaults :refer [wrap-defaults site-defaults]]
            [ring.util.response :as response]
            [clojure.java.io :as io])
  (:gen-class))

(def log-file "/data/storage.log")

(defn ensure-log-file []
  (let [file (io/file log-file)]
    (when-not (.exists file)
      (.mkdirs (.getParentFile file))
      (.createNewFile file))))

(defn append-log [content]
  (ensure-log-file)
  (spit log-file (str content "\n") :append true))

(defn read-log []
  (ensure-log-file)
  (try
    (slurp log-file)
    (catch Exception _
      "")))

(defn handle-post-log [request]
  (let [body (slurp (:body request))]
    (append-log body)
    (-> (response/response "OK")
        (response/content-type "text/plain"))))

(defn handle-get-log []
  (let [content (read-log)]
    (-> (response/response content)
        (response/content-type "text/plain"))))

(defroutes app-routes
  (POST "/log" request (handle-post-log request))
  (GET "/log" [] (handle-get-log))
  (route/not-found "Not Found"))

(def app
  (wrap-defaults app-routes (assoc site-defaults :security {:anti-forgery false})))

(defn -main
  [& _]
  (println "Starting Storage service on port 3000")
  (jetty/run-jetty app {:port 3000 :host "0.0.0.0"}))