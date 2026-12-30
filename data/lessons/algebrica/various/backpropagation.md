> Conteúdo adaptado de [Algebrica](https://algebrica.org/backpropagation/), CC BY-NC 4.0

# Retropropagação

Treinar uma rede neural significa escolher pesos que minimizem uma perda, e o
gradiente da perda em relação a cada peso é necessário para cada atualização.
A **retropropagação** calcula todos esses gradientes em uma única varredura
para trás, reutilizando resultados intermediários: é a regra da cadeia,
memoizada ao longo do grafo de computação da rede.

## Passagem Direta e Perda

Fixe os pesos e execute a rede para frente: cada camada aplica seus pesos,
adiciona os vieses e passa o resultado por uma ativação, produzindo uma
previsão \(\hat{y}\). Uma **perda** \(\ell(\hat{y}, y)\) avalia a previsão
em relação ao alvo, erro quadrático médio para regressão, entropia cruzada para
classificação. A passagem direta armazena em cache cada valor intermediário,
porque a passagem para trás vai precisar deles.

## Varredura para Trás

Partindo de \(d\ell\), percorra o grafo no sentido inverso. Em cada nó,
multiplique o gradiente que chega pelo jacobiano local do nó e passe o
resultado aos seus predecessores. Uma matriz de pesos \(W\) com entrada \(h\)
e saída \(o = Wh\) recebe o gradiente \(dW = (do) h^T\) e passa
\(W^T (do)\) para trás. Uma única varredura produz cada \(dW\) a um custo
proporcional a uma única avaliação direta, em vez de uma avaliação completa
por peso nas diferenças finitas ingênuas.

## Atualização por Descida do Gradiente

Com os gradientes em mãos, cada peso dá um passo ladeira abaixo:
\(W \leftarrow W - \eta \, dW\) para a taxa de aprendizado \(\eta\). Repetir
passagem direta, passagem para trás e atualização sobre minilotes é a **descida
do gradiente estocástica**. Um \(\eta\) grande demais diverge; pequeno demais
avança lentamente. Momento e variantes adaptativas (Adam) suavizam a
trajetória, mas todas elas consomem os gradientes que a retropropagação
fornece.
