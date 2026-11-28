job "academy-runnerd" {
  datacenters = ["dc1"]
  node_pool   = "gpu"
  type        = "service"

  group "runnerd" {
    count = 1

    constraint {
      attribute = "${attr.unique.hostname}"
      value     = "thinkstation1"
    }

    network {
      mode = "host"
      port "http" {
        static = 8096
      }
    }

    service {
      name     = "academy-runnerd"
      port     = "http"
      provider = "nomad"

      check {
        type     = "http"
        path     = "/health"
        interval = "15s"
        timeout  = "3s"
      }
    }

    task "runnerd" {
      driver = "raw_exec"

      config {
        command = "/opt/academy/runnerd"
      }

      env {
        LISTEN_ADDR       = ":8096"
        CONTROL_PLANE_URL = "http://172.16.1.6:8085"
        WORKER_NODE       = "thinkstation1"
      }

      template {
        data        = <<EOH
RUNNER_AUTH_TOKEN={{ with nomadVar "nomad/jobs/academy" }}{{ .runner_auth_token }}{{ end }}
EOH
        destination = "secrets/runnerd.env"
        env         = true
      }

      resources {
        cpu    = 2000
        memory = 2048
      }
    }
  }
}
