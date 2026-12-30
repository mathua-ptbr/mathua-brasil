> Conteúdo adaptado de [Algebrica](https://algebrica.org/monotone-sequences/), CC BY-NC 4.0

## Definição

1.Uma [sequência](<../sequences/>) de números reais pode exibir um padrão particularmente regular de crescimento ou decaimento: cada termo pode ser consistentemente maior que o anterior, ou consistentemente menor. Sequências com essa propriedade são chamadas de monótonas. Seja $\\{a_n\\}_{n \in \mathbb{N}}$ uma sequência de números reais. A sequência é dita monotonicamente crescente se a seguinte condição vale para todo índice:

$$ a_n \leq a_{n+1} \quad \forall n \in \mathbb{N} $$

2.Se a desigualdade for estrita, a sequência é chamada de estritamente crescente. De modo análogo, a sequência é monotonicamente decrescente se o inverso valer para todo índice:

$$ a_n \geq a_{n+1} \quad \forall n \in \mathbb{N} $$

3.e estritamente decrescente se $a_n > a_{n+1}$ para todo $n$. Uma sequência é chamada de monótona se for monotonicamente crescente ou monotonicamente decrescente.

4.Uma sequência constante, na qual todo termo é igual ao mesmo valor, satisfaz tanto $a_n \leq a_{n+1}$ quanto $a_n \geq a_{n+1}$ para todo $n$, e é, portanto, tanto crescente quanto decrescente sob a definição não estrita. Ela não é, no entanto, nem estritamente crescente nem estritamente decrescente, já que a condição $a_n = a_{n+1}$ vale ao longo de toda a sequência.

## O teorema da convergência monótona

5.A importância das sequências monótonas reside no resultado a seguir, que fornece uma caracterização completa de sua convergência. Uma sequência monótona de [números reais](<../properties-of-real-numbers/>) converge se e somente se é limitada. Além disso, se $\\{a_n\\}$ é monotonicamente crescente e limitada superiormente, então seu [limite](<../limits/>) é igual ao supremo de sua imagem.

$$ \lim_{n \to \infty} a_n = \sup\\\\{a_n : n \in \mathbb{N}\\\\} $$

6.De modo análogo, se $\\{a_n\\}$ é monotonicamente decrescente e limitada inferiormente, então seu limite é igual ao ínfimo de sua imagem.

$$ \lim_{n \to \infty} a_n = \inf\\\\{a_n : n \in \mathbb{N}\\\\} $$

7.A demonstração do caso crescente é a seguinte. Seja $L = \sup\\{a_n : n \in \mathbb{N}\\}$, que existe como número real finito porque a sequência é limitada superiormente. Seja $\varepsilon > 0$.

8.Como $L$ é a menor cota superior, o valor $L - \varepsilon$ não é uma cota superior para a sequência, e existe, portanto, um índice $N$ tal que $a_N > L - \varepsilon$.

9.Como a sequência é crescente, todo termo subsequente satisfaz $a_n \geq a_N > L - \varepsilon$ para todo $n \geq N$. Como $L$ é uma cota superior, temos também $a_n \leq L < L + \varepsilon$ para todo $n$.

10.Combinando essas duas desigualdades, obtemos $|a_n - L| < \varepsilon \forall n \geq N$, que é exatamente a definição de convergência para $L$.

> 11.
> 
> O teorema conecta a convergência diretamente ao [supremo e ao ínfimo](<../supremum-and-infimum/>) da sequência, mostrando que sequências monótonas sempre convergem para um valor de fronteira de sua imagem quando são limitadas, e divergem para o infinito quando não são.

## Exemplo

12.Considere a sequência definida pela seguinte expressão:

$$ a_n = 1 - \frac{1}{n} $$

13.Cada termo satisfaz $a_n < a_{n+1}$, pois subtrair uma quantidade menor de 1 produz um resultado maior à medida que $n$ aumenta. A sequência é, portanto, estritamente crescente. Ela também é limitada superiormente por 1, já que $a_n < 1$ para todo $n$ finito. Pelo teorema da convergência monótona, a sequência converge, e seu limite é igual ao supremo de sua imagem.

$$ \lim_{n \to \infty} \left(1 - \frac{1}{n}\right) = 1 $$


14.Como segundo exemplo, considere a sequência definida recursivamente da seguinte forma:

$$ a_1 = 2, \qquad a_{n+1} = \frac{a_n}{2} + \frac{1}{a_n} $$

15.Para mostrar que a sequência é decrescente, examinamos o sinal de $a_{n+1} - a_n$.

$$ a_{n+1} - a_n = \frac{a_n}{2} + \frac{1}{a_n} - a_n = \frac{1}{a_n} - \frac{a_n}{2} = \frac{2 - a_n^2}{2a_n} $$

16.Essa expressão é negativa sempre que $a_n > \sqrt{2}$, o que agora mostramos valer para todo $n \geq 1$. Pela desigualdade AM-GM aplicada a $\frac{a_n}{2}$ e $\frac{1}{a_n}$, temos o seguinte:

$$ a_{n+1} = \frac{a_n}{2} + \frac{1}{a_n} \geq 2\sqrt{\frac{a_n}{2} \cdot \frac{1}{a_n}} = 2 \cdot \frac{1}{\sqrt{2}} = \sqrt{2} $$

17.Como $a_1 = 2 > \sqrt{2}$, e cada termo satisfaz $a_{n+1} \geq \sqrt{2}$, a sequência é limitada inferiormente por $\sqrt{2}$ e estritamente decrescente. O teorema da convergência monótona garante, portanto, que ela converge para algum limite $L \geq \sqrt{2}$.

18.Para identificar $L$, passamos ao limite na relação recursiva. Como $a_{n+1} \to L$ e $a_n \to L$, obtemos a equação:

$$L = \frac{L}{2} + \frac{1}{L}$$

19.que se simplifica para $L^2 = 2$. Dado que $L \geq \sqrt{2} > 0$, concluímos que $L = \sqrt{2}$. Este exemplo ilustra como o teorema da convergência monótona pode ser usado para estabelecer a convergência e localizar o limite de uma sequência definida recursivamente, mesmo quando não há uma expressão de forma fechada disponível para o termo geral.

## Sequências monótonas ilimitadas

20.Se uma sequência monótona não é limitada, o teorema da convergência monótona implica que ela não pode convergir para nenhum limite finito. Isso não é meramente uma falha do teorema: é uma afirmação precisa sobre o comportamento da sequência. Uma sequência crescente que é ilimitada superiormente tem termos que eventualmente excedem qualquer número real fixado, por maior que seja, e a sequência, portanto, diverge para $+\infty$. De modo simétrico, uma sequência decrescente que é ilimitada inferiormente diverge para $-\infty$.

21.A sequência $a_n = n$ é o exemplo mais simples do primeiro caso. Ela é estritamente crescente e não tem cota superior, logo diverge para $+\infty$. Um exemplo menos imediato é a sequência das somas parciais da série harmônica, definida pela seguinte expressão:

$$ s_n = \sum_{k=1}^{n} \frac{1}{k} = 1 + \frac{1}{2} + \frac{1}{3} + \cdots + \frac{1}{n} $$

22.Essa sequência é estritamente crescente, pois cada novo termo adiciona uma quantidade positiva. Se ela é limitada superiormente é uma questão não trivial, e a resposta é negativa: a série harmônica diverge, logo $s_n \to +\infty$.

23.A divergência é lenta o suficiente para que a ausência de limitação não seja imediatamente aparente pela inspeção numérica (por exemplo, $s_{100} \approx 5{,}187$ e $s_{10000} \approx 9{,}787$), mas a sequência cresce sem limite.

> 24.
> 
> Este exemplo mostra que uma sequência crescente pode ser ilimitada mesmo quando seus termos crescem muito lentamente, e que o teorema da convergência monótona não oferece atalho: a limitação deve ser verificada, não presumida.

## Monotonicidade eventual

25.Na prática, a condição de monotonicidade não precisa valer desde o primeiro termo de uma sequência. Uma sequência é chamada de eventualmente crescente se existe um índice $N$ tal que $a_n \leq a_{n+1}$ para todo $n \geq N$, e eventualmente decrescente se $a_n \geq a_{n+1}$ para todo $n \geq N$. O segmento inicial da sequência, constituído pelos finitos termos anteriores ao índice $N$, é irrelevante para a questão da convergência.

26.Isso é consequência de um princípio geral na teoria das sequências: a convergência é uma propriedade da cauda de uma sequência, ou seja, depende apenas do que acontece para índices suficientemente grandes. Modificar ou remover qualquer número finito de termos no início de uma sequência deixa sua convergência e seu limite inteiramente inalterados. O teorema da convergência monótona, portanto, aplica-se sem modificação a sequências eventualmente monótonas:

27.

  * Se uma sequência é eventualmente crescente e limitada superiormente, ela converge.
  * Se ela é eventualmente decrescente e limitada inferiormente, ela também converge.


28.Como ilustração, considere a sequência cujo termo geral é o seguinte:

$$ a_n = \frac{n^2 - 5n}{n + 1} $$

29.Os primeiros termos são negativos e a sequência inicialmente decresce, mas a partir de um certo índice os termos se tornam positivos e a sequência cresce sem limite. A sequência é eventualmente crescente, mas ilimitada superiormente, logo diverge. A limitação não pode ser retirada da hipótese do teorema.

O Gráfico

Definição

A estrutura do verbete é mostrada no mapa conceitual, onde cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.
