# Soluções de Mínimos Quadrados

## Quando um sistema não tem solução

Um sistema sobredeterminado geralmente não tem solução exata, porque o lado direito não pertence ao espaço coluna da matriz de coeficientes. Os mínimos quadrados substituem a solução exata impossível pelo vetor do espaço coluna que está mais próximo dos dados.

Esta seção desenvolve a ideia e a conecta com a álgebra linear ao redor.

- Reconhecer um sistema sobredeterminado inconsistente
- Descrever o objetivo dos mínimos quadrados
- Distinguir soluções exatas e aproximadas

## As equações normais

As equações normais expressam a condição de otimalidade de que o resíduo é ortogonal ao espaço coluna. Resolvê-las fornece a projeção dos dados sobre o espaço coluna e o vetor de coeficientes do modelo que melhor se ajusta.

Esta seção desenvolve a ideia e a conecta com a álgebra linear ao redor.

- Escrever as equações normais
- Resolver um pequeno sistema normal
- Interpretar a projeção sobre o espaço coluna

## Resíduos e ajuste

Os resíduos medem a distância vertical entre os valores observados e os valores previstos. A soma dos quadrados dos resíduos é minimizada pela solução de mínimos quadrados, e comparar essa soma entre modelos candidatos mostra qual deles se ajusta melhor aos dados.

Esta seção desenvolve a ideia e a conecta com a álgebra linear ao redor.

- Calcular um resíduo
- Somar os quadrados dos resíduos
- Comparar retas candidatas pelo tamanho do resíduo
