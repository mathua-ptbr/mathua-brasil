# Intervalo de confiança para uma média com t

Quando o desvio padrão populacional é desconhecido, um intervalo de confiança para uma média usa o desvio padrão amostral e um valor crítico t. A distribuição t tem caudas mais pesadas do que a distribuição normal, então o intervalo é mais largo. Essa largura extra é o preço de estimar a dispersão a partir da mesma amostra que fornece a média.

## Por que t substitui z

O erro padrão da média amostral é estimado por

\[
SE = \frac{s}{\sqrt{n}},
\]

em que \(s\) é o desvio padrão amostral. Se o desvio padrão populacional \(\sigma\) fosse conhecido, a média padronizada seria normal. Com \(s\) em seu lugar, a razão

\[
t = \frac{\bar{x} - \mu}{s/\sqrt{n}}
\]

tem distribuição t com \(n-1\) graus de liberdade, desde que a população subjacente seja aproximadamente normal ou a amostra seja grande o suficiente para que o teorema central do limite ajude.

Os graus de liberdade são \(n-1\), e não \(n\), porque o desvio padrão amostral é calculado em torno da média amostral e um grau de liberdade é gasto nessa média. À medida que os graus de liberdade aumentam, a distribuição t se aproxima da normal padrão, e o valor crítico cai em direção a 1,96 para 95 por cento de confiança.

## A margem de erro

A margem de erro é

\[
E = t^* \frac{s}{\sqrt{n}},
\]

em que \(t^*\) é o valor crítico bilateral para o nível de confiança escolhido e \(n-1\) graus de liberdade. Para 95 por cento de confiança e 8 graus de liberdade, o valor crítico é 2,306. Uma amostra com desvio padrão 10 e tamanho 9, portanto, tem erro padrão \(10/3\) e margem \(2,306 \times 10/3 \approx 7,687\).

O valor crítico deve corresponder aos graus de liberdade. Usar o valor normal 1,96 com uma amostra pequena subestima a margem e produz um intervalo estreito demais. Esse erro é comum porque os softwares frequentemente informam os dois valores e os rótulos são fáceis de confundir.

A margem é uma semilargura, não uma largura total. O intervalo se estende a mesma distância acima e abaixo da média amostral, então sua largura total é o dobro da margem.

## Extremos do intervalo

O intervalo é

\[
\left(\bar{x} - t^* \frac{s}{\sqrt{n}}, \; \bar{x} + t^* \frac{s}{\sqrt{n}}\right).
\]

Se a média amostral é 52 e a margem é 7,687, o intervalo vai de 44,313 a 59,687. A interpretação é sobre o procedimento: se muitas amostras fossem retiradas e o mesmo cálculo fosse repetido, cerca de 95 por cento dos intervalos resultantes conteriam a média verdadeira. Não é uma afirmação de que a média verdadeira tem 95 por cento de probabilidade de estar neste intervalo em particular.

O intervalo é mais largo quando a amostra é pequena, quando o desvio padrão é grande ou quando o nível de confiança é maior. Esses três efeitos entram todos pelo mesmo produto, e é por isso que a margem é a quantidade a ser inspecionada primeiro.
