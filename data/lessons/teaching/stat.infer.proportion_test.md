# O teste z para uma proporção

O teste z para uma proporção compara uma proporção amostral com uma proporção populacional alegada. É o análogo, para proporções, do teste z para uma amostra de uma média.

## Uma única proporção populacional

A hipótese nula nomeia um valor $p_0$. A proporção amostral é

$$\hat{p} = \frac{x}{n},$$

em que $x$ é o número de sucessos e $n$ é o tamanho da amostra. Para um teste bilateral, a hipótese alternativa diz que $p \ne p_0$.

## Erro padrão sob a hipótese nula

O erro padrão usa a proporção da hipótese nula, não a proporção amostral:

$$SE = \sqrt{\frac{p_0(1-p_0)}{n}}.$$

Usar o valor da hipótese nula mantém o teste honesto: o modelo hipotetizado determina a variabilidade esperada sob esse modelo.

## A estatística z para uma proporção

A estatística de teste é

$$z = \frac{\hat{p} - p_0}{SE}.$$

A aproximação normal é razoável quando $n p_0$ e $n(1-p_0)$ são ambos pelo menos cerca de 10. Caso contrário, um teste binomial exato é mais seguro.

## Interpretando o resultado

Um $z$ positivo grande significa que a proporção amostral está bem acima do valor alegado, na direção que o modelo nulo mede. Um $z$ negativo grande significa que ela está bem abaixo. O valor-p transforma essa distância em uma probabilidade, perguntando com que frequência um $z$ pelo menos tão extremo apareceria se $p_0$ fosse verdadeiro.

O teste pressupõe observações independentes e uma amostra pequena em relação à população. Uma pesquisa que amostra o mesmo domicílio duas vezes, ou que sorteia de uma lista com entradas duplicadas, quebra a independência e faz o erro padrão ficar pequeno demais, de modo que o teste exagera suas evidências. Relate a proporção amostral, o valor da hipótese nula, o erro padrão e o valor-p em conjunto, porque a estatística sozinha não diz quão grande é a diferença em termos práticos.
