# A Distribuição Normal

Esta aula desenvolve a definição, o cálculo principal e a interpretação da ideia.

## A curva em sino

Uma variável aleatória normal com média $\mu$ e variância $\sigma^2$ tem densidade

$$f(x)=\frac{1}{\sigma\sqrt{2\pi}}e^{-(x-\mu)^2/(2\sigma^2)}.$$

A curva é simétrica em relação a $\mu$. O desvio padrão $\sigma$ define a largura: um $\sigma$ maior torna a curva mais baixa e mais larga, enquanto a área total permanece igual a um.

A família normal é fechada sob a adição de membros independentes e sob transformações afins. Esses dois fatos explicam por que médias de muitos efeitos independentes pequenos costumam ser aproximadamente normais.

## Padronização

Toda questão sobre a normal pode ser reduzida à normal padrão $Z$ com média zero e variância um. A padronização é

$$z=\frac{x-\mu}{\sigma}.$$

Um valor abaixo da média fornece um $z$ negativo, e um valor acima da média fornece um $z$ positivo. A tabela da normal padrão ou uma rotina numérica fornece então probabilidades como $P(Z\le z)$.

A transformação é reversível: $x=\mu+\sigma z$. Revertê-la é como uma probabilidade é convertida de volta em uma medida na escala original.

## A regra empírica

Para qualquer distribuição normal, cerca de 68 por cento da probabilidade está dentro de um desvio padrão em relação à média, cerca de 95 por cento dentro de dois, e cerca de 99,7 por cento dentro de três. Esses números são aproximações, não identidades exatas, mas são precisos o suficiente para uma verificação rápida.

Um valor a mais de três desvios padrões da média é incomum sob o modelo. Isso, por si só, não prova um erro ou um valor atípico, porque valores incomuns de fato ocorrem, mas é um motivo para inspecionar a observação e o modelo.
