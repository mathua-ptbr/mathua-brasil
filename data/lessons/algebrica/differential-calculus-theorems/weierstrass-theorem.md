> Conteúdo adaptado de [Algebrica](https://algebrica.org/weierstrass-theorem/), CC BY-NC 4.0

## Enunciado

Seja \( f : [a,b] \to \mathbb{R} \) uma [função](<../functions/>) contínua em um intervalo fechado e limitado \( [a,b] \). Então existem pontos \( x_{\min}, x_{\max} \in [a,b] \) tais que:

\[f(x_{\min}) \le f(x) \le f(x_{\max}) \quad \forall \; x \in [a,b] \]

Em outras palavras, uma [função contínua](<../continuous-functions/>) em um intervalo fechado atinge tanto o seu mínimo quanto o seu máximo. Esse resultado é frequentemente chamado de Teorema do Valor Extremo. O gráfico a seguir ilustra o teorema: a função atinge um máximo e um mínimo em dois pontos interiores do intervalo \( [a, b] \).

![](/diagrams/algebrica/weierstrass-theorem-1.png)

É útil relacionar a notação com a figura. A quantidade \( f(x_{\max}) \) denota o valor da função no ponto marcado como Max no gráfico, isto é, o ponto mais alto atingido no intervalo. Da mesma forma, \( f(x_{\min}) \) representa o valor da função no ponto marcado como min, onde o gráfico atinge o seu valor mais baixo.


Cada hipótese desempenha um papel preciso.

  * O intervalo deve ser fechado e limitado. Fechado significa que os extremos estão incluídos. Limitado significa que ele tem comprimento finito. Juntas, essas condições expressam a compacidade na reta real.

  * A continuidade é igualmente essencial. O teorema não exige diferenciabilidade. Ele exige apenas que a função não tenha saltos nem descontinuidades no intervalo.

  * Se qualquer uma das condições for removida, a conclusão pode falhar.


Uma demonstração completa está além do escopo desta página, mas a ideia principal é direta. Em um intervalo fechado e limitado, uma função contínua não pode divergir nem pular valores. Como o intervalo inclui os seus extremos e a continuidade impede saltos, a função não apenas se aproxima dos seus maiores e menores valores; ela de fato os atinge.

## Por que fechado e limitado importa

Considere a função \( f(x) = x \) no intervalo aberto \( (0,1) \).

![](/diagrams/algebrica/weierstrass-theorem-2.png)

A função é contínua, mas não tem máximo nem mínimo nesse intervalo. O ínfimo é 0 e o supremo é 1, mas nenhum desses valores é atingido, pois os extremos não estão incluídos.


Considere agora \( f(x) = \dfrac{1}{x} \) em \( (0,1] \). O intervalo é limitado, mas não é fechado. A função é contínua no seu [domínio](<../determining-the-domain-of-a-function/>), mas não atinge um máximo. Quando \( x \to 0^+ \), a função cresce sem limite.

###### Esses exemplos mostram que a compacidade do domínio não é um detalhe técnico, mas a razão estrutural pela qual o teorema vale.

## Exemplo 1

Vejamos agora uma aplicação concreta do teorema. Considere a função:

\[f(x) = x^3 - 3x \]

no intervalo \( [-2,2] \). Trata-se de um [polinômio](<../polynomials/>), portanto contínuo em toda a reta real. Em particular, é contínuo no intervalo fechado e limitado \( [-2,2] \). Pelo teorema de Weierstrass, já sabemos que a função deve atingir tanto um máximo quanto um mínimo em algum ponto desse intervalo. Para determinar onde esses valores extremos ocorrem, procedemos usando o cálculo diferencial. Primeiro calculamos a [derivada](<../derivatives/>):

\[f'(x) = 3x^2 - 3 = 3(x^2 - 1) \]

Os pontos críticos são obtidos resolvendo \( f'(x)=0 \):

\[3(x^2 - 1)=0 \quad \rightarrow \quad x^2=1 \]

assim temos:

\[x=-1 \quad x=1 \]

Esses são os únicos pontos interiores onde a inclinação da reta tangente se anula. No entanto, os extremos absolutos em um intervalo fechado também podem ocorrer nos extremos do intervalo. Por esse motivo, calculamos o valor da função em todos os candidatos: os pontos críticos e os extremos.

\[\begin{array}{ll} f(-2) = -2 & f(-1) = 2 \\\\[6pt] f(1) = -2 & f(2) = 2 \end{array} \]

Comparando esses valores, observamos que o valor máximo é 2, atingido em \( x=-1 \) e \( x=2 \), enquanto o valor mínimo é \( -2 \), atingido em \( x=-2 \) e \( x=1 \).

###### Em resumo, um ponto importante deste exemplo é que o teorema de Weierstrass não nos diz onde os valores extremos estão localizados, nem quantos são. Ele simplesmente garante que eles existem. É a derivada que nos permite encontrá-los explicitamente.

## A imagem de uma função contínua

Seja \( f \) contínua em um intervalo fechado e limitado \( [a,b] \). Pelo teorema de Weierstrass, \( f \) atinge um valor mínimo \( m \) e um valor máximo \( M \) em \( [a,b] \). Isso significa que existem pontos \( x_{\min}, x_{\max} \in [a,b] \) tais que

\[f(x_{\min}) = m \qquad f(x_{\max}) = M \]

Pelo
