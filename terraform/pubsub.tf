resource "google_pubsub_topic" "task_events" {
  name = "task-events"
}

resource "google_pubsub_subscription" "task_events_sub" {
  name  = "task-events-sub"
  topic = google_pubsub_topic.task_events.id
}
