> Conteúdo adaptado de [Algebrica](https://algebrica.org/binomial-equations/), CC BY-NC 4.0

## O que são equações binomiais

Equações binomiais são um tipo específico de [equações](<../equations>) algébricas que envolvem apenas dois termos, normalmente expressas na forma:

\[ax^n + b = 0\]

  * \(a\) e \(b\) são constantes.
  * \(x\) é uma variável elevada a uma potência \(n\), em que \(n\) é um [número inteiro](<../integers/>) positivo.


##### Existem diferentes estratégias para resolver essas equações, dependendo do valor de \( n \). Quando \( n \) é um número inteiro ímpar, a equação geralmente tem uma única solução real. Se \( n \) for par, a existência de soluções reais depende do sinal do lado direito: por exemplo, a equação não tem soluções reais se for necessário extrair uma raiz de índice par de um número negativo. Em contextos mais avançados, as soluções também podem incluir números complexos, especialmente quando se trabalha com resultados negativos ou não reais.

## Equações com grau menor que dois

Se o valor de \(n\) for igual a 1, a equação dada se reduz a uma simples [equação do 1º grau](<../linear-equations>) na forma \(ax + b = 0\), que pode ser resolvida isolando a variável \(x\) e encontrando o valor correspondente.

\[ax+b= 0 \quad \rightarrow \quad x = \frac{-b}{a} \]

Se o valor de \(n\) for igual a 2, a equação dada se reduz a uma [equação do 2º grau](<../quadratic-equations>) na forma \(ax^2 + b = 0\), que pode ser resolvida usando a [fórmula de Bhaskara](<../quadratic-formula>) ou, de modo mais direto, calculando a raiz quadrada do termo \(\large{\frac{-b}{a}}\):

\[x = \pm \sqrt{\frac{-b}{a}} \]

##### Essa fórmula fornece soluções reais apenas quando \( -\dfrac{b}{a} \geq 0 \). Caso contrário, a equação tem [soluções complexas](<../quadratic-equations-with-complex-solutions/>).

## Equações com grau maior que dois

Se \(n\) for maior que 2, estamos lidando com um caso relativamente simples de uma equação com grau maior que dois. Em geral, tais [equações](<../equations>) podem ser resolvidas calculando a raiz de índice n do valor \(\large{\frac{-b}{a}}\), considerando dois casos distintos, dependendo de \(n\) ser par ou \(n\) ser ímpar:

Quando \(n\) é par e \(\large{\frac{-b}{a}}\) é positivo, temos duas soluções distintas, ou uma única solução se \(\large{\frac{-b}{a}}\) for igual a 0, na forma:

\[x = \pm \sqrt[\Large{n}]{\frac{-b}{a}} \]

Quando \(n\) é par e \(\large{\frac{-b}{a}}\) é negativo, a equação não tem soluções no conjunto dos [números reais](<../types-of-numbers>).


Quando \(n\) é ímpar, há sempre uma única solução na forma:

\[x = \sqrt[\Large{n}]{\frac{-b}{a}} \]

De fato, a [raiz](<../roots>) de índice n de um número negativo só é possível quando o índice da raiz é ímpar. Essa operação aritmética é matematicamente válida e pode ser executada usando a mesma metodologia dos números reais positivos. O resultado da extração da raiz de índice n de um número negativo também é negativo, exceto quando o índice é um número par. Nesses casos, não há solução real.

## Exemplo 1

Resolva a equação binomial \(x^3-27 = 0\).

Temos:

\begin{align*} x^3 &= 27 \\\\[0.6em] x &= \sqrt[\Large{3}]{27} x & = 3 \end{align*}

##### Nesse caso, \(n\) é ímpar e o número sob a raiz é positivo, então a equação admite uma única solução real.

A solução da equação é: \[x = 3 \]

## Exemplo 2

Resolva a equação binomial \(x^3 + 8 = 0\).

Temos:

\begin{align*} x^3 &= -8 \\\\[0.6em] x &= \sqrt[\large{3}]{-8} \end{align*}

Nesse caso, \(n\) é ímpar e o número sob a raiz é negativo, então a equação admite uma única solução real.

A solução da equação é: \[x= -2\]

## Exemplo 3

Resolva a equação binomial \(x^4 +5 = 0\).

Temos:

\begin{align*} x^4 &= -5 \\\\[0.6em] x &= \sqrt[\large{4}]{-5} \end{align*}

Nesse caso, \(n\) é par e o número sob a raiz é negativo, então a equação não admite soluções reais.

A solução da equação é: \[\nexists x \in \mathbb{R}\]

##### De fato, os exemplos apresentados são apenas ilustrações genéricas de equações facilmente solucionáveis. Na prática, é possível encontrar casos em que [equações polinomiais](<../polynomial-equations/>) complexas podem ser reduzidas a equações binomiais, que, como demonstrado, podem ser resolvidas usando métodos diretos
