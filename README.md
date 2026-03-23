# Deploy Cloud Run

API em Go que recebe um CEP, busca a cidade correspondente e retorna a temperatura atual em Celsius, Fahrenheit e Kelvin.

## URL no Cloud Run

[https://deploy-cloud-run-554149983270.e us-central1.run.app](https://deploy-cloud-run-554149983270.us-central1.run.app)

## Endpoint

```bash
GET /weather?cep=01001000
```

Exemplo:

```bash
curl "https://deploy-cloud-run-554149983270.us-central1.run.app/weather?cep=01001000"
```

Resposta de sucesso:

```json
{"temp_C":28.5,"temp_F":83.3,"temp_K":301.65}
```

## Rodando localmente

Build da imagem:

```bash
docker build -t deploy-cloud-run .
```

Rodando localmente:

```bash
docker run -p 8080:8080 deploy-cloud-run
```

Teste da API:

```bash
curl "http://localhost:8080/weather?cep=01001000"
```

## Testes

```bash
go test ./... -count=1
```

## APIs usadas

- ViaCEP
- Open-Meteo

Observação:

O enunciado cita ViaCEP e WeatherAPI, mas também permite o uso de APIs similares. Neste projeto foi usado o Open-Meteo no lugar da WeatherAPI para consultar a temperatura atual, sem alterar o contrato da API entregue.