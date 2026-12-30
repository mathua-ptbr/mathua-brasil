# Redes Neurais Recorrentes

**RNN:** Para uma sequência, mantenha um estado oculto atualizado como $h_t = \tanh(W_{hh}h_{t-1} + W_{xh}x_t + b)$: os mesmos pesos $W_{hh}, W_{xh}$ reutilizados a cada passo. A memória persiste porque cada estado alimenta o próximo.

## Resolvido: desenrolando três passos

Tome as entradas $x_1, x_2, x_3$ com estado inicial $h_0 = 0$, $W_{hh} = 0,5$, $W_{xh} = 1$, $b = 0$:
1. $h_1 = \tanh(0,5\cdot 0 + 1\cdot x_1)$: com $x_1 = 1$, $h_1 = \tanh(1) \approx 0,76$.
2. $h_2 = \tanh(0,5\cdot 0,76 + x_2)$: com $x_2 = 0$, $h_2 = \tanh(0,38) \approx 0,36$, o passado permanece, pela metade.
3. $h_3 = \tanh(0,5\cdot 0,36 + x_3)$: com $x_3 = -1$, $h_3 = \tanh(-0,82) \approx -0,68$, nova entrada mais memória que se desvanece.

Assim, desenrolar transforma a recorrência em uma rede profunda feedforward com pesos compartilhados: a mesma função $f$ aplicada a cada passo, memória carregada por $h_t$.

## Resolvido: os gradientes se desvanecem

Tome a retropropagação por 10 passos em que cada jacobiano escala os gradientes por 0,5:
1. Um passo para trás multiplica por 0,5; dois passos por $0,5^2 = 0,25$.
2. Dez passos dão $0,5^{10} \approx 0,001$, a influência da primeira entrada quase desaparecida.
3. Dependências longas, portanto, treinam de forma glacial: o sinal decai exponencialmente com a distância.

Assim, RNNs simples lembram passos recentes e esquecem os distantes, o gradiente que se desvanece, quantificado como multiplicação repetida abaixo de 1.

## Quando os portões são necessários

As LSTMs corrigem o decaimento com portões de entrada, esquecimento e saída que permitem aos gradientes fluir sem escala por um estado de célula. Use células com portões (LSTM, GRU) para dependências de longo alcance; a recorrência simples basta apenas para históricos curtos.
