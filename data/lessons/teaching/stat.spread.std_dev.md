# Desvio padrão

O desvio padrão mede o quão distante um conjunto de dados costuma estar da sua média. Ele é a raiz quadrada da variância, portanto está nas mesmas unidades dos dados.

## O desvio padrão como uma distância

Para uma população de $N$ valores com média $\mu$, o desvio padrão é

$$\sigma = \sqrt{\frac{1}{N}\sum_{i=1}^{N}(x_i-\mu)^2}.$$

Cada termo é uma distância ao quadrado em relação à média. Dividir por $N$ calcula a média dessas distâncias ao quadrado. A raiz quadrada devolve a resposta às unidades originais.

Um desvio padrão pequeno significa que os valores se concentram perto da média. Um desvio padrão grande significa que eles se espalham mais longe.

## Calculando a dispersão populacional e amostral

A variância populacional de $2, 2, 8, 8$ é 9, porque cada valor está a 3 de distância da média 5. O desvio padrão populacional é $\sqrt{9}=3$.

Para uma amostra de $n$ valores, a variância amostral divide os desvios ao quadrado por $n-1$ em vez de $n$. O desvio padrão amostral é a raiz quadrada dessa quantidade.

O denominador $n-1$ corrige a tendência de uma amostra subestimar a dispersão da população da qual ela veio.

## Comparando distribuições

Dois conjuntos de dados podem ter a mesma média e desvios padrão diferentes. O conjunto $48, 49, 50, 51, 52$ está concentrado em torno de 50. O conjunto $30, 40, 50, 60, 70$ tem o mesmo centro, mas um desvio padrão muito maior.

Ao comparar a dispersão, compare os desvios padrão apenas quando as unidades e as médias forem comparáveis. Um desvio padrão de 5 significa algo diferente para rendas em reais do que para alturas em centímetros.
