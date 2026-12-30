# Condições de Karush-Kuhn-Tucker

As condições de KKT estendem a regra dos multiplicadores de Lagrange para restrições de desigualdade. Elas combinam a estacionariedade da lagrangiana, a viabilidade primal, a viabilidade dual e a folga complementar. Para um problema convexo que satisfaz uma qualificação, elas são suficientes além de necessárias.

## Testando um ponto de KKT

Verifique quatro coisas: o gradiente da lagrangiana se anula, toda restrição é satisfeita, todo multiplicador de desigualdade é não negativo, e cada folga multiplicada pelo seu multiplicador é zero. Uma falha em qualquer uma delas desqualifica o ponto. A ordem das verificações importa apenas para a legibilidade, não para a conclusão.

## Resolvendo um pequeno sistema

Suponha um conjunto ativo, iguale a zero os multiplicadores inativos, resolva as equações de estacionariedade junto com as restrições ativas, depois verifique os sinais e a viabilidade dos inativos. Se um multiplicador tiver o sinal errado, o conjunto ativo suposto está errado e outro deve ser testado. Para problemas pequenos, essa enumeração é prática.

## Identificando uma condição ausente

Um candidato que satisfaz a estacionariedade e a viabilidade, mas não os sinais dos multiplicadores, não é um ponto de KKT. A condição ausente é quase sempre a viabilidade dual ou a folga complementar. Nomear qual delas falha é mais útil do que relatar uma falha genérica.

KKT é o certificado de otimalidade padrão para problemas com restrições. Ele unifica restrições de igualdade e de desigualdade e fornece os multiplicadores que a análise de sensibilidade lê.
