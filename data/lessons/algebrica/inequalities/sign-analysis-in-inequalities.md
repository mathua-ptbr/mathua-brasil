> Conteúdo adaptado de [Algebrica](https://algebrica.org/sign-analysis-in-inequalities/), CC BY-NC 4.0

## O que é análise de sinais

A análise de sinais de inequações é um método para determinar os intervalos em que uma dada expressão é positiva, negativa ou nula. Essa abordagem é especialmente valiosa para resolver [inequações polinomiais](<../polynomials>) e [inequações racionais](https://algebrica.org/rational-inequalities/) e para analisar o comportamento de funções em [domínios](<../determining-the-domain-of-a-function/>) especificados.


O sinal de um produto é determinado por se o número de fatores negativos é par ou ímpar. Um produto é positivo se o número de fatores negativos for par, e negativo se o número de fatores negativos for ímpar. Temos:

\[\begin{align} +\times + &\quad = + \\\ +\times - &\quad = - \\\ -\times - &\quad = + \\\ -\times + &\quad = - \end{align} \]

## Exemplo 1

Vamos considerar uma [inequação quadrática](<../quadratic-inequalities/>) simples:

\[x^2 + x - 2 > 0 \]

Precisamos determinar o conjunto de valores de x que satisfazem a inequação. Primeiro, podemos [fatorar o polinômio](<../factoring-ac-method/>) na forma:

\[(x - 1)(x + 2) > 0 \]

De acordo com a regra do sinal do produto, esse polinômio fatorado no produto de dois fatores é positivo quando a seguinte condição é satisfeita:

\[\begin{align} &x - 1 > 0 \to x > 1 \\\\[6pt] &x + 2 > 0 \to x > -2 \end{align} \]

Os valores \(x = 1\) e \(x = -2\) dividem a reta real em intervalos disjuntos. Como a expressão é [contínua](<../continuous-functions/>) e só pode mudar de sinal em seus zeros, seu sinal permanece constante em cada intervalo. Esses valores são então marcados em uma reta numérica, com \(+\) e \(-\) indicando o sinal em cada intervalo.

| | \[-2 \]| \[1 \]  
---|---|---|---  
\( x - 1 > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
\( x +2 > 0 \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)| \( \boldsymbol{+} \)  
\( (x - 1)(x+2) > 0 \)| \( \boldsymbol{+} \)| \( \boldsymbol{-} \)| \( \boldsymbol{+} \)  
  

Na última linha, inserimos o resultado do produto dos sinais entre o sinal da linha 1 e o da linha 2, para cada intervalo. Os intervalos que satisfazem nossa inequação inicial \( (x - 1)(x + 2) > 0 \) são:

\[x < -2 \quad \text{e} \quad x > 1 \]

Em notação de intervalos, o conjunto solução é:

\((-\infty, -2) \cup (1, +\infty) \)

###### Se a inequação for não estrita, os zeros da expressão pertencem à solução. Para a inequação: \(x^2 + x - 2 \geq 0\) o procedimento é idêntico, mas como a inequação também é satisfeita quando \(f(x) = 0\), os zeros \(x = -2\) e \(x = 1\) estão incluídos no conjunto solução \((-\infty, -2] \cup [1, +\infty)\).

## Procedimento sistemático para análise de sinais

Em geral, a análise de sinais de inequações segue um procedimento sistemático que se aplica de forma consistente a qualquer expressão polinomial ou racional.

  * Reescreva a inequação na forma \(f(x) > 0\) (ou \(< 0\), \(\geq 0\), \(\leq 0\)), com zero no lado direito.
  * Fatore \(f(x)\) em um produto ou quociente de fatores lineares ou irredutíveis. Para inequações racionais, analise o numerador e o denominador independentemente.
  * Encontre os zeros de cada fator. Zeros do denominador nunca pertencem à solução e devem ser marcados na reta numérica com um círculo aberto.
  * Organize os zeros em ordem crescente ao longo da reta real, particionando assim \(\mathbb{R}\) em intervalos disjuntos. Para cada intervalo, determine o sinal de cada fator.
  * Combine os sinais para cada intervalo usando a regra do produto: o sinal geral é positivo se o número de fatores negativos for par e negativo se for ímpar. Fatores com multiplicidade par não produzem mudança de sinal em seu zero correspondente.
  * Identifique os intervalos em que o sinal geral satisfaz a inequação original. Para inequações estritas, exclua os zeros da solução; para inequações não estritas, inclua-os. Sempre exclua os zeros do denominador.
  * Apresente a solução usando notação de conjuntos, combinando intervalos disjuntos com \(\cup\).


## Representação geométrica

Traçando a curva nos eixos, obtemos:

![](/diagrams/algebrica/sign-analysis-1.png)

Dessa forma, resolvemos a inequação usando a tabela de sinais sem recorrer à resolução da equação quadrática associada por meio da [fórmula de Bhaskara](<../quadratic-formula>), o que teria levado ao mesmo resultado.

De fato, quando a inequação é da forma \( ax^2 + bx + c \ge 0 \) ou \( ax^2 + bx + c > 0 \), e a [equação quadrática](<../quadratic-equations/>) correspondente \( ax^2 + bx + c = 0 \) tem duas soluções reais distintas \( x_1 < x_2 \), temos:

\[\begin{align} &x \leq x_1 \lor x \geq x_2 &&\text{para} \quad ax^2+bx+c \geq 0 \\\ &x < x_1 \lor x > x_2 &&\text{para} \quad ax^2+bx+c > 0 \end{align} \]

Se uma função \( f(x) \) é [contínua](<../continuous-functions/>) em um intervalo \([a,b]\) e \( f(a) \) e \( f(b) \) têm sinais opostos, então pelo
