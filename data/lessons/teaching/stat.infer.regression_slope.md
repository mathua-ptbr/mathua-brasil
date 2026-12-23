# Inferência para o coeficiente angular da regressão

O coeficiente angular ajustado é uma estimativa obtida a partir de uma amostra. A inferência para o coeficiente angular pergunta se o coeficiente angular populacional poderia ser zero, o que significaria ausência de relação linear.

## O coeficiente angular como estimativa

A hipótese nula geralmente é $H_0: \beta_1 = 0$. A hipótese alternativa afirma que o coeficiente angular populacional é positivo, negativo ou diferente de zero.

Um coeficiente angular amostral diferente de zero não é suficiente por si só. Amostras aleatórias provenientes de uma população com coeficiente angular zero ainda podem produzir uma reta de mínimos quadrados inclinada.

## Erro padrão do coeficiente angular

O erro padrão do coeficiente angular mede o quanto a estimativa variaria entre amostras. Ele cresce com a dispersão dos resíduos e diminui à medida que os valores da variável explicativa se espalham.

Mais observações e uma amplitude maior de valores de $x$ tornam o coeficiente angular mais preciso. Extrapolar muito além do intervalo observado continua sendo arriscado mesmo quando o coeficiente angular é preciso.

## Teste para o coeficiente angular

A estatística de teste é

$$t = \frac{b_1}{SE(b_1)},$$

com $n - 2$ graus de liberdade para uma regressão linear simples. Para uma regressão simples, testar um coeficiente angular nulo fornece o mesmo valor-p que testar uma correlação nula.

Um intervalo de confiança para o coeficiente angular combina a estimativa com seu erro padrão. Se o intervalo exclui o zero, os dados são inconsistentes com um coeficiente angular populacional nulo naquele nível de confiança.
