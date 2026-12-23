# Tamanho de efeito

Um valor-p diz se um efeito é detectável, mas não diz qual é o tamanho desse efeito. Uma diferença muito pequena pode ser significativa em uma amostra grande, e uma diferença grande pode passar despercebida em uma amostra pequena. O tamanho de efeito mede a magnitude em uma escala que não depende do tamanho da amostra, e é por isso que ele acompanha todo resultado de teste.

## Diferença de médias padronizada

O d de Cohen expressa a distância entre duas médias em unidades de desvio padrão:

\[
d = \frac{\bar{x} - \mu}{s}
\]

para uma comparação de uma amostra, e

\[
d = \frac{\bar{x}_1 - \bar{x}_2}{s_{\text{agrupado}}}
\]

para dois grupos. O denominador torna o resultado adimensional, de modo que um d de 0,5 significa que as médias diferem em meio desvio padrão, seja a medida em segundos ou em quilogramas.

O sinal indica a direção. Um d positivo significa que a primeira média é maior, e um d negativo significa que ela é menor. A magnitude indica o tamanho, e os rótulos aproximados usuais são pequeno perto de 0,2, médio perto de 0,5 e grande perto de 0,8. Esses rótulos são convenções das ciências sociais, não limiares matemáticos.

Um d igual a zero significa que as médias coincidem. Isso não significa que os grupos são idênticos, pois as distribuições ainda podem diferir em dispersão ou forma. O tamanho de efeito resume um aspecto de uma diferença, não todos os aspectos.

## Recuperando a diferença de médias

A fórmula pode ser rearranjada para recuperar as unidades originais:

\[
\bar{x} - \mu = d \, s.
\]

Se um estudo reporta d = 0,8 e um desvio padrão de 5 pontos, as médias diferem em 4 pontos. Essa conversão é a primeira coisa que um leitor deve fazer, porque as unidades são aquilo sobre o que quem decide pode agir. Um efeito padronizado é comparável entre estudos, enquanto a diferença bruta é o que uma política ou um plano de tratamento precisa.

A direção inversa também funciona. Dada uma diferença de médias bruta e um desvio padrão, a divisão produz o efeito padronizado. É assim que uma meta-análise coloca estudos com escalas diferentes em um único eixo.

A conversão pressupõe que o desvio padrão é a régua adequada para a comparação. Para uma variável assimétrica, o desvio padrão pode não descrever bem a dispersão, e uma medida padronizada diferente pode ser preferível.

## Tamanho de efeito para duas amostras

Para dois grupos independentes, o denominador é o desvio padrão agrupado:

\[
s_{\text{agrupado}} = \sqrt{\frac{(n_1-1)s_1^2 + (n_2-1)s_2^2}{n_1+n_2-2}}.
\]

O valor agrupado pondera a variância de cada grupo pelos seus graus de liberdade. Quando os grupos têm o mesmo tamanho e o mesmo desvio padrão, o valor agrupado é simplesmente esse desvio padrão comum.

Um d para duas amostras usa a diferença entre as médias dos grupos no numerador e o desvio padrão agrupado no denominador. O resultado responde à mesma pergunta da versão de uma amostra: quão distantes estão os grupos, medidos pela dispersão das próprias observações?

O desvio padrão agrupado não deve ser usado quando os grupos têm dispersões muito diferentes ou tamanhos muito diferentes. Nesse caso, uma diferença padronizada baseada em um dos grupos, ou uma diferença bruta com os dois desvios padrão reportados, é mais honesta do que um único número agrupado.
