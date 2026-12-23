# Distribuição lognormal

Uma variável aleatória positiva é lognormal quando seu logaritmo tem distribuição normal. O nome descreve a transformação, não a forma da densidade. Preços, rendas, tamanhos de partículas e tempos de espera que crescem em porcentagens, e não em quantidades fixas, costumam se ajustar a esse modelo, porque uma soma de muitos pequenos efeitos multiplicativos se torna normal na escala logarítmica.

## O logaritmo é normal

Escreva \(X\) para a variável positiva e seja

\[
\ln X \sim N(\mu, \sigma^2).
\]

Os parâmetros \(\mu\) e \(\sigma\) descrevem a escala logarítmica, não a escala original. A mediana de \(X\) é \(e^{\mu}\), porque a distribuição normal é simétrica em relação a \(\mu\) e a exponencial é crescente. Metade da probabilidade está abaixo de \(e^{\mu}\) e metade acima.

A moda é \(e^{\mu - \sigma^2}\), que fica abaixo da mediana sempre que \(\sigma > 0\). A densidade é assimétrica à direita na escala original, embora seja simétrica na escala logarítmica. Essa assimetria é a marca visível de uma variável lognormal.

Um erro comum é ler \(\mu\) como a média de \(X\). Ele é a média de \(\ln X\). A média de \(X\) é maior que \(e^{\mu}\), e a diferença cresce com \(\sigma\).

## Mediana e média

A média de uma variável lognormal é

\[
E[X] = e^{\mu + \sigma^2/2}.
\]

O fator extra \(e^{\sigma^2/2}\) é o efeito da assimetria à direita. Quando \(\sigma\) é pequeno, o fator fica próximo de um, e a média fica próxima da mediana. Quando \(\sigma\) é grande, a média pode ficar bem acima da mediana, porque alguns poucos valores muito grandes puxam a média para cima.

Por exemplo, se \(\ln X\) tem média 1,2 e desvio padrão 0,4, então a mediana é \(e^{1,2} \approx 3,3201\). A média é \(e^{1,2 + 0,16/2} = e^{1,28} \approx 3,5966\). A média supera a mediana, como deve acontecer em uma distribuição assimétrica à direita.

A variância é \(e^{2\mu + \sigma^2}(e^{\sigma^2} - 1)\). Ela não é necessária em toda questão, mas mostra o mesmo padrão: tanto a média quanto a variância são controladas pelos parâmetros da escala logarítmica por meio de fatores exponenciais.

## A razão entre média e mediana

Dividir a média pela mediana cancela o fator \(e^{\mu}\) e deixa

\[
\frac{E[X]}{\text{mediana}(X)} = e^{\sigma^2/2}.
\]

Essa razão depende apenas do desvio padrão na escala logarítmica. É uma medida compacta da assimetria: uma razão de 1 diz que a média e a mediana coincidem, e uma razão de 2 diz que a média é o dobro da mediana.

Como a razão é adimensional, ela pode ser comparada entre variáveis medidas em unidades diferentes. Isso é útil quando duas distribuições de renda têm moedas diferentes, mas uma forma semelhante. A razão informa a forma sem a escala.

O mesmo fator aparece na fórmula da média, então os dois resultados são um único fato visto de duas direções. Calcular qualquer um dos dois serve para conferir o outro, e essa consistência vale a pena ser usada quando um resultado parece surpreendente.
