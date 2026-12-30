# Restrições ativas e inativas

Uma restrição de desigualdade é ativa quando vale com igualdade e inativa quando vale com folga. Em um ótimo, apenas restrições ativas podem ter multiplicadores positivos, e as inativas podem ser ignoradas localmente. Identificar o conjunto ativo reduz um problema com restrições a um problema com restrições de igualdade.

## Identificando restrições ativas

Calcule o valor de cada restrição no ponto e compare seu lado esquerdo com seu limite. Igualdade significa ativa; uma desigualdade estrita significa inativa. A comparação deve usar a mesma tolerância do solucionador, pois um valor um fio de cabelo abaixo do limite é efetivamente ativo numericamente.

## Testando um candidato

Em um candidato, verifique quais restrições estão ativas e, em seguida, resolva o sistema de estacionariedade com restrições de igualdade para essas. Os multiplicadores das restrições inativas são zero pela folga complementar. Um multiplicador positivo em uma restrição inativa desqualifica o candidato.

## Contando desigualdades ativas

Conte as restrições que valem com igualdade no ponto. Em duas variáveis, duas restrições ativas independentes fixam um vértice, uma deixa uma aresta e nenhuma deixa um ponto interior. A contagem é uma verificação rápida de que a geometria corresponde à álgebra.

O conjunto ativo é a estrutura de igualdade local de um problema com restrições. Encontrá-lo corretamente é a maior parte do trabalho ao resolver à mão um modelo com restrições de desigualdade.
