# Distribuições estacionárias

**Distribuição estacionária:** um vetor de probabilidades $\pi$ que a matriz de transição deixa inalterado, $\pi P = \pi$, de modo que a lei do estado não varia com o tempo.

## As equações de balanço

A estacionariedade diz que a probabilidade que entra em cada estado é igual à probabilidade que sai, de modo que a distribuição permanece inalterada após um passo. Escrever as equações e resolvê-las fornece a lei estacionária. Para uma cadeia de dois estados, o balanço de fluxo dá a probabilidade estacionária do estado um como a taxa de subida dividida pela soma das duas taxas.

## Resolvido: uma cadeia de dois estados

Uma cadeia passa do estado zero para o estado um com probabilidade zero vírgula três e do estado um para o estado zero com probabilidade zero vírgula sete. A probabilidade estacionária do estado um é zero vírgula três dividido pela soma zero vírgula três mais zero vírgula sete, que é 0,3. Na estacionariedade, a chance de estar no estado um supera ligeiramente a chance de estar no estado zero porque a taxa de descida é maior.

## Existência e unicidade

Uma cadeia finita que é irredutível, ou seja, todo estado pode ser alcançado a partir de qualquer outro, e aperiódica tem uma única distribuição estacionária, e a distribuição após muitos passos converge para ela independentemente do ponto de partida. Se a cadeia não for irredutível, pode haver várias leis estacionárias. Essas são as condições suficientes padrão para que o comportamento de longo prazo esteja bem definido.
