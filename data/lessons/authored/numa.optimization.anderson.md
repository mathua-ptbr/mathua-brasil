# Aceleração de Anderson

A aceleração de Anderson combina uma iteração de ponto fixo com um pequeno histórico de resíduos anteriores. A mistura frequentemente transforma uma iteração de convergência lenta em uma rápida, sem usar nenhuma derivada.

## O histórico

O método armazena os últimos \(m\) resíduos e resolve um pequeno problema de mínimos quadrados para os coeficientes de mistura. Um histórico de profundidade \(m\) custa \(O(m^{2})\) de trabalho por passo.

## O passo de mistura

Um fator de amortecimento \(\beta\) entre zero e um interpola entre a iterada simples e a acelerada. Definir \(\beta=1\) aplica a correção completa e \(\beta=0\) recupera a iteração original.

## A economia

Em uma contração com taxa \(\rho\), a iteração simples precisa de cerca de \(k\) passos para reduzir o erro por um fator 10. A aceleração geralmente remove uma fração fixa desses passos, em vez de alterar a própria taxa.

Para verificar seu entendimento, conte os resíduos armazenados, pondere a correção e conte os passos economizados.

O método acelera uma aplicação de ponto fixo e nunca precisa do jacobiano.
