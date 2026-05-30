package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	CollectSuccess = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "collect_success_total",
			Help: "Количество успешных сборов данных",
		},
		[]string{"source", "symbol"},
	)

	CollectError = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "collect_error_total",
			Help: "Количество ошибок при сборе данных",
		},
		[]string{"source"},
	)

	CurrentPrice = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "market_price",
			Help: "Текущая цена актива",
		},
		[]string{"source", "symbol"},
	)

	QueuePublished = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "queue_published_total",
			Help: "Количество сообщений отправленных в очередь",
		},
		[]string{"queue"},
	)
)

func Init() {
	prometheus.MustRegister(CollectSuccess)
	prometheus.MustRegister(CollectError)
	prometheus.MustRegister(CurrentPrice)
	prometheus.MustRegister(QueuePublished)
}
