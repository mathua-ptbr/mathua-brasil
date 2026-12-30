# Desbalanceamento de Classes

**Desbalanceamento de classes:** As classes ocorrem com frequências muito diferentes, então um modelo pode obter uma boa pontuação prevendo sempre a classe majoritária. A acurácia esconde isso; precisão, revocação e a matriz de confusão expõem o problema.

## Por que a acurácia esconde a minoria

Com 990 negativos e 10 positivos, prever sempre negativo tem 99 por cento de acurácia e não captura nenhum dos positivos. O erro que importa está concentrado nos 10 casos que a média ignora, então um único número não consegue descrever o classificador.

## Resolvido: um classificador com 99 por cento de classe majoritária

1. O modelo que sempre prevê negativo acerta em 990 casos e erra em 10.
2. A acurácia é $990/1000 = 0,99$.
3. A revocação na classe positiva é $0/10 = 0$, e a precisão é indefinida porque o modelo nunca prevê positivo.

## Reamostragem e pesos de classe

Sobreamostrar a minoria, subamostrar a maioria ou ponderar a perda pela frequência inversa das classes — todas essas abordagens mudam o que o modelo otimiza. A reamostragem altera os dados e pode causar sobreajuste nos pontos duplicados da minoria; os pesos de classe mantêm os dados e mudam o custo. De qualquer forma, avalie na distribuição original, não na reamostrada.
