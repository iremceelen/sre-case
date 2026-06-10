# SRE Case

Bu çalışmada Kubernetes üzerinde çalışan bir uygulamanın Prometheus metrikleri kullanılarak izlenmesi ve belirli koşullar oluştuğunda otomatik remediation aksiyonu alınması amaçlanmıştır.

Senaryoda örnek bir uygulama geliştirilmiş, uygulamadan alınan metrikler Prometheus tarafından toplanmış ve ayrı bir health-controller uygulaması ile değerlendirilmiştir.

Health-controller belirlenen hata eşiğinin aşılması durumunda ilgili pod'u silerek Kubernetes'in yeni bir pod oluşturmasını sağlamaktadır. Ayrıca gerçekleştirilen aksiyonlar Kubernetes Event olarak kaydedilmektedir.

## Kullanılan Bileşenler

* Kubernetes (Kind)
* Golang
* Prometheus
* ServiceMonitor
* Elasticsearch
* Kibana

## Çalışma Mantığı

Uygulama üzerinde oluşan hatalar `test_app_errors_total` metriği ile takip edilmektedir.

Health-controller her 30 saniyede bir Prometheus'u aşağıdaki sorgu ile kontrol etmektedir:

```promql
increase(test_app_errors_total[5m])
```

Son 5 dakikadaki hata sayısı belirlenen eşik değerini geçtiğinde aşağıdaki aksiyonlar alınmaktadır:

* İlgili pod silinir
* Kubernetes Event oluşturulur
* Deployment tarafından yeni pod oluşturulur
* Cooldown mekanizması devreye girer
* Aynı hata nedeniyle pod'un tekrar tekrar silinmesi engellenir

Cooldown mekanizması sayesinde Prometheus üzerinde tutulan geçmiş hata verilerinin yeni oluşturulan podları da etkilemesi ve remediation döngüsü oluşması engellenmiştir.

## Test Senaryosu

1. Uygulamanın `/error` endpointi çağrılarak hata metriği artırılır.
2. Prometheus ilgili metriği toplar.
3. Health-controller hata sayısını tespit eder.
4. Belirlenen eşik değerinin aşılması durumunda pod silinir.
5. Deployment yeni pod oluşturur.
6. Remediation aksiyonu Kubernetes Event olarak kaydedilir.
7. Cooldown mekanizması sayesinde sistemin kararlı şekilde çalışması sağlanır.

## Ekran Görüntüleri

### Prometheus Metric Collection

Prometheus üzerinde uygulama metriklerinin toplandığının görüntüsü.

### Running Pods

Ortamda çalışan Kubernetes bileşenleri.

### Health Controller Remediation

Health-controller tarafından gerçekleştirilen remediation aksiyonlarının log çıktıları.

### Kubernetes Events

Oluşturulan remediation eventlerinin görüntülenmesi.

### Kibana Dashboard

ELK bileşenlerinin çalıştığını gösteren ekran görüntüsü.

## Geliştirilebilecek Noktalar

* Pod bazlı metrik değerlendirmesi
* Log bazlı remediation
* Çoklu controller senaryoları için leader election
* Fluent Bit entegrasyonunun tamamlanarak logların Elasticsearch'e aktarılması
