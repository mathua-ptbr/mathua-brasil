# Intervalo de confiança para uma proporção

Uma proporção é uma média disfarçada. Codifique cada sucesso como um e cada fracasso como zero, e a proporção amostral é a média desses zeros e uns. O intervalo de confiança segue o mesmo padrão do intervalo para uma média, com um erro padrão construído a partir da própria proporção.

## O erro padrão de uma proporção

Para uma amostra de tamanho \(n\) com proporção amostral \(\hat{p}\), o erro padrão estimado é

\[
SE(\hat{p}) = \sqrt{\frac{\hat{p}(1-\hat{p})}{n}}.
\]

O numerador é a variância de Bernoulli e o denominador a reduz pelo tamanho da amostra. O maior erro padrão para um \(n\) fixo ocorre em \(\hat{p} = 0,5\), onde o produto \(\hat{p}(1-\hat{p})\) atinge um quarto. É por isso que pesquisas próximas de uma disputa empatada precisam de amostras maiores para a mesma margem.

O erro padrão tem as mesmas unidades de uma proporção, então fica entre zero e um. Um erro padrão de 0,05 diz que a proporção amostral tipicamente difere da proporção verdadeira em cerca de cinco pontos percentuais. A aproximação é baseada na distribuição normal e funciona melhor quando tanto \(n\hat{p}\) quanto \(n(1-\hat{p})\) são pelo menos cerca de dez.

## A margem de erro

A margem de erro é o valor crítico multiplicado pelo erro padrão:

\[
E = z^* \sqrt{\frac{\hat{p}(1-\hat{p})}{n}}.
\]

Para 95 por cento de confiança o valor crítico é 1,96. Para 90 por cento é 1,645, e para 99 por cento é 2,576. O valor crítico vem da distribuição normal padrão porque a proporção amostral é aproximadamente normal para amostras grandes.

Uma pesquisa de 400 respondentes com \(\hat{p} = 0,5\) tem erro padrão \(\sqrt{0,25/400} = 0,025\). A margem de 95 por cento é \(1,96 \times 0,025 = 0,049\), ou 4,9 pontos percentuais. Dobrar o tamanho da amostra dividiria o erro padrão pela raiz quadrada de dois, e é por isso que reduzir uma margem pela metade custa quatro vezes a amostra.

A margem usa a proporção estimada, não um valor populacional suposto. Se a proporção verdadeira é desconhecida, o valor amostral é a única estimativa disponível, e o intervalo é construído em torno dele.

## Lendo o intervalo

O intervalo é

\[
\hat{p} \pm z^* \sqrt{\frac{\hat{p}(1-\hat{p})}{n}}.
\]

Com a pesquisa acima, o intervalo vai de 0,451 a 0,549. A interpretação correta é novamente sobre o procedimento: cerca de 95 por cento dos intervalos construídos dessa forma a partir de amostras repetidas conteriam a proporção verdadeira. O intervalo particular ou a contém ou não.

O intervalo não é uma previsão sobre a próxima amostra. Uma nova pesquisa do mesmo tamanho tem seu próprio erro amostral, e a dispersão dos resultados de novas pesquisas é maior que o intervalo de confiança para a média. Essa distinção entre um intervalo de confiança e um intervalo de previsão é a mesma que aparece na regressão.

Quando o intervalo inclui 0,5, uma afirmação de que a população está dividida igualmente é compatível com os dados. Quando ele está inteiramente acima ou abaixo de 0,5, os dados apontam para um lado. A largura do intervalo diz quão forte é essa evidência, então os extremos são mais informativos do que uma conclusão de sim ou não.
