> Conteúdo adaptado de [Algebrica](https://algebrica.org/composite-functions/), CC BY-NC 4.0

## O que são funções compostas

Quando falamos de funções compostas, referimo-nos ao processo de aplicar uma [função](<../functions>) ao resultado de outra. Em outras palavras, dadas duas funções \( f(x) \) e \( g(x) \), uma função composta é formada ao calcular \( g \) na saída de \( f \). Isso é denotado por:

\[g \circ f= g(f(x)) \]

Isso significa que primeiro aplicamos \( f \) à entrada \( x \), e então aplicamos \( g \) ao resultado.

![](/diagrams/algebrica/composite-functions-1-1.png)

##### Este diagrama ilustra o conceito de função composta: a entrada \( x \) do conjunto \( A \) é primeiro mapeada para \( f(x) \) no conjunto \( B \), e então \( f(x) \) é mapeada para \( g(f(x)) \) no conjunto \( C \), resultando na composição \( g \circ f \).


Mais formalmente, sejam dadas duas funções \( f(x) \) e \( g(x) \) tais que:

  * \(f \colon A \rightarrow B \)
  * \(g \colon B \rightarrow C \)
  * \(f(A) \subseteq B\)


A função composta é definida da seguinte forma:

\[g \circ f \colon x \in A \rightarrow g(f(x)) \in C \]

Isso significa que a função \( g \circ f \) mapeia cada elemento \( x \) do [domínio](<../determining-the-domain-of-a-function/>) \( A \) para o valor \( g(f(x)) \), desde que a imagem de \( f \) esteja contida no domínio de \( g \).

## Exemplo

Considere as seguintes funções:

  * \( f(x) = 2x + 3 \)
  * \( g(x) = x^2 \)


Queremos definir a função composta \(g \circ f = g(f(x)) \). Vamos começar calculando \( f(x) \):

\[f(x) = 2x + 3 \]

Agora substituímos isso em \( g(x) \):

\[g(f(x)) = g(2x + 3) = (2x + 3)^2 \]

Portanto, a função composta é: \[g \circ f = (2x + 3)^2 \]

## Composição com a função inversa

Se uma função \( f \) é composta com sua [inversa](<../inverse-function>) \( f^{-1} \), o resultado é a função identidade, que mapeia cada elemento de um conjunto para si mesmo:

\[f(f^{-1}(x)) = f^{-1}(f(x)) = x \]

##### Esta operação é válida apenas se a função \( f \) for invertível, ou seja, se for ao mesmo tempo injetora (um a um) e sobrejetora sobre seu domínio.

Quando a composição entre duas funções está bem definida, isto é, quando a saída da primeira função está dentro do domínio da segunda, podemos escrever:

\[g(f(x)) \equiv g \circ f \quad \text{e} \quad f(g(x)) \equiv f \circ g \]

Essa notação destaca que a composição de funções **não é comutativa**: em geral, a ordem em que as funções são compostas afeta o resultado, e vale o seguinte:

\[g \circ f \neq f \circ g \]

## Exemplo

Vamos demonstrar com um exemplo simples que a composição de funções não é uma operação comutativa, isto é, em geral, \( g \circ f \neq f \circ g \). Considere as duas funções:

  * \( f(x) = e^x \)
  * \( g(x) = x + 1 \)


Calcule \( f \circ g \): \[f \circ g = f(g(x)) = f(x + 1) = e^{x + 1} \]

Calcule \( g \circ f \): \[g \circ f = g(f(x)) = g(e^x) = e^x + 1 \]

Temos:

  * \( (f \circ g)(x) = e^{x + 1} = e \cdot e^x \)
  * \( (g \circ f)(x) = e^x + 1 \)


Essas expressões não são iguais e isso prova que a composição de funções não é comutativa.
