# Classificadores por votação

## Votos

Um classificador por votação combina os rótulos previstos por vários modelos. Na votação rígida, cada modelo contribui com um voto. O rótulo com o maior número de votos vence.

A contagem de votos não é o mesmo que uma probabilidade. Um modelo que prevê um rótulo contribui com um voto, independentemente de sua confiança.

## Maioria

Uma maioria exige mais da metade dos votos. Com cinco votantes, três votos são maioria. Com um número par de votantes, é possível haver empate.

A margem de vitória é a diferença entre as contagens de votos vencedora e perdedora. Uma margem maior significa que o conjunto está menos dividido.

## Empates

Um empate não tem maioria estrita. A regra de desempate decide a saída, por exemplo, escolhendo o menor rótulo ou usando um modelo de reserva. A regra deve ser fixada antes da avaliação.

Informe a regra de desempate junto com o resultado. Um empate desfeito de forma arbitrária torna o conjunto difícil de reproduzir.

Uma verificação final é reafirmar a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
