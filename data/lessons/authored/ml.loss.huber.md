# Perda de Huber

## Abaixo do limiar

Para um resíduo dentro do limiar delta, a perda de Huber é metade do resíduo ao quadrado. Isso é o mesmo que o erro quadrático próximo de zero, de modo que erros pequenos são suavizados.

O limiar controla a troca. Um delta maior mantém mais resíduos na região quadrática.

## Acima do limiar

Para um resíduo além do limiar, a perda de Huber torna-se linear. A perda é delta vezes o resíduo absoluto menos metade de delta. O crescimento linear reduz a influência de grandes valores atípicos.

As duas partes se encontram com valores e inclinações coincidentes no limiar. Isso torna a perda diferenciável nesse ponto.

## Comparando as perdas

O erro quadrático cresce quadraticamente e é sensível a valores atípicos. O erro absoluto cresce linearmente e é robusto, mas menos suave próximo de zero. A perda de Huber combina o comportamento quadrático próximo de zero com o comportamento linear longe dele.

A diferença entre o erro quadrático e a perda de Huber é maior para resíduos grandes. Para resíduos pequenos, as duas perdas são idênticas.

Uma verificação final é reescrever a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
