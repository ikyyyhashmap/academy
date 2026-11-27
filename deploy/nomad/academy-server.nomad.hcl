job "academy-server" {
  datacenters = ["dc1"]
  node_pool   = "infra"
  type        = "service"

  group "server" {
    count = 1

    constraint {
      attribute = "${attr.unique.hostname}"
      value     = "dell1"
    }

    network {
      mode = "host"
      port "http" {
        static = 8085
      }
    }

    service {
      name     = "academy-web"
      port     = "http"
      provider = "nomad"

      check {
        type     = "http"
        path     = "/api/health"
        interval = "15s"
        timeout  = "3s"
      }
    }

    task "server" {
      driver = "podman"

      config {
        image        = "localhost/academy-server:latest"
        network_mode = "host"
        force_pull   = false
      }

      env {
        LISTEN_ADDR   = ":8085"
        WEB_DIST_DIR  = "/app/web/dist"
        CONTENT_DIR   = "/app/content"
        AUTO_MIGRATE  = "true"
        # Set to "true" when terminating HTTPS at HAProxy
        COOKIE_SECURE = "false"
      }

      template {
        data        = <<EOH
DATABASE_URL=postgres://academy:{{ with nomadVar "nomad/jobs/academy" }}{{ .pg_password }}{{ end }}@127.0.0.1:5432/academy?sslmode=disable
FLAG_HMAC_SECRET={{ with nomadVar "nomad/jobs/academy" }}{{ .flag_hmac_secret }}{{ end }}
FORGEJO_WEBHOOK_SECRET={{ with nomadVar "nomad/jobs/academy" }}{{ .forgejo_webhook_secret }}{{ end }}
EOH
        destination = "secrets/server.env"
        env         = true
      }

      resources {
        cpu    = 1000
        memory = 512
      }
    }
  }
}
