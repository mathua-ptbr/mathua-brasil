# Intervalos de previsão

Um intervalo de previsão estima onde uma única nova observação vai cair, enquanto um intervalo de confiança estima onde está a resposta média. O intervalo de previsão é sempre mais largo, porque uma nova observação carrega seu próprio erro aleatório além da incerteza na média ajustada. Confundir os dois é um dos erros mais comuns em regressão aplicada.

## Uma nova observação é mais difícil de prever

A reta ajustada fornece uma estimativa da resposta média em um valor escolhido do preditor. Uma nova observação nesse valor difere da média ajustada por dois motivos: a própria média é estimada e a observação tem seu próprio ruído em torno da média. A variância do erro de previsão, portanto, tem duas partes:

\[
\operatorname{Var}(y_{\text{new}} - \hat{y}) = \sigma^2 + \operatorname{Var}(\hat{y}).
\]

O primeiro termo é o ruído da nova observação. O segundo é a incerteza da média ajustada. Um intervalo de confiança para a média usa apenas o segundo termo, por isso é mais estreito.

O termo extra não diminui até zero conforme a amostra cresce. Mesmo com uma estimativa perfeita da média, uma nova observação ainda varia em torno dessa média. É por isso que um intervalo de previsão tem um piso, enquanto um intervalo de confiança pode se tornar arbitrariamente estreito com dados suficientes.

## A semi-amplitude

O intervalo de previsão tem a forma

\[
\hat{y} \pm t^* s_{\text{pred}},
\]

em que \(s_{\text{pred}}\) é o erro padrão de previsão e \(t^*\) é o valor crítico com os graus de liberdade da regressão. A semi-amplitude é o produto dos dois, e é a quantidade a relatar quando o intervalo é descrito.

Para uma previsão com \(t^* = 2{,}306\) e \(s_{\text{pred}} = 3{,}4\), a semi-amplitude é \(2{,}306 \times 3{,}4 \approx 7{,}84\). Se o valor ajustado é 50, o intervalo vai de cerca de 42,16 a 57,84. Os extremos superior e inferior são simétricos em torno do valor ajustado.

O valor crítico é maior para amostras pequenas e para níveis de confiança mais altos. Um intervalo de 95 por cento usa um multiplicador menor que um intervalo de 99 por cento, e uma regressão com poucos graus de liberdade usa um valor t maior que uma com muitos.

## Combinando os dois erros padrão

O erro padrão de previsão é

\[
s_{\text{pred}} = \sqrt{s_e^2 + s_{\text{mean}}^2},
\]

em que \(s_e\) é o erro padrão residual e \(s_{\text{mean}}\) é o erro padrão da média ajustada no valor escolhido do preditor. As duas contribuições se somam em quadratura, não diretamente, porque são fontes independentes de variação.

Se o erro padrão residual é 3 e o erro padrão da média é 4, o erro padrão de previsão é \(\sqrt{9+16} = 5\). Os números pitagóricos tornam a combinação exata e mostram que o erro de previsão é sempre pelo menos tão grande quanto qualquer um dos componentes.

O erro padrão da média é menor perto do centro dos dados do preditor e cresce em direção às extremidades. Um intervalo de previsão é, portanto, mais estreito perto da média dos preditores, e se alarga nos extremos. Esse alargamento é um alerta de que previsões muito fora do intervalo observado são menos confiáveis.
