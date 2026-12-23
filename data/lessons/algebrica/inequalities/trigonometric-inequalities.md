> Conteúdo adaptado de [Algebrica](https://algebrica.org/trigonometric-inequalities/), CC BY-NC 4.0

## Introdução

1.Uma inequação trigonométrica é uma [inequação](<../inequalities/>) na qual a incógnita aparece como argumento de uma ou mais funções trigonométricas. Diferentemente das inequações algébricas, o conjunto solução é tipicamente uma união infinita de intervalos, consequência da natureza periódica das funções envolvidas. Esta página aborda os três casos fundamentais, envolvendo [seno e cosseno](<../sine-and-cosine/>) e [tangente](<../tangent-and-cotangent/>), e em seguida examina como expressões mais complexas podem ser reduzidas a essas formas padrão.


2.O método para resolver inequações trigonométricas baseia-se em uma interpretação geométrica do [círculo trigonométrico](<../unit-circle/>). Dado o ponto determinado pelo [ângulo](<../angles-and-angular-measure/>) $x$ no círculo trigonométrico:

x O y T S R P r θ O segmento OP, que representa o  raio do círculo, está sobre o círculo trigonométrico  e, portanto, tem comprimento 1.

3.

  * $\sin x$ é a coordenada vertical do ponto (segmento $\overline{PR}$).
  * $\cos x$ é a coordenada horizontal do ponto (segmento $\overline{OR}$).
  * $\tan x$ é a razão entre as duas coordenadas, representada geometricamente pela ordenada do ponto em que a reta que passa pela origem e pelo ponto encontra a reta vertical tangente ao círculo em $(1, 0)$, (segmento $\overline{ST}$).


4.Determinar onde essas grandezas são maiores ou menores que um valor especificado constitui a abordagem geométrica para resolver tais inequações. Como o seno e o cosseno são periódicos com período $2\pi$, e a tangente com período $\pi$, as soluções identificadas dentro de um único período devem ser generalizadas para toda a reta real somando múltiplos inteiros do período correspondente.

## Inequações envolvendo o seno

5.Considere uma inequação da forma abaixo, em que $k$ é uma constante real.

$$\sin x > k$$

6.Dois casos extremos podem ser resolvidos imediatamente. Quando $k \geq 1$ a inequação não tem solução, pois $\sin x \leq 1$ para todo $x$; quando $k < -1$ ela é satisfeita por todo número real, pois $\sin x \geq -1$. O caso relevante é, portanto, $-1 \leq k < 1$.

7.O primeiro passo é localizar o [ângulo de referência](<../reduction-formulas-and-reference-angles/>) $\alpha = \arcsin k$, que está em $[-\pi/2, \pi/2]$ e é o mesmo ângulo que resolve a [equação trigonométrica](<../trigonometric-equations/>) associada $\sin x = k$. No círculo trigonométrico, a condição $\sin x > k$ é satisfeita no arco em que a coordenada vertical excede $k$. Esse arco percorre o sentido anti-horário de $\alpha$ até $\pi - \alpha$.

x y α π-α sin x > k vale onde quer que o  arco do círculo trigonométrico esteja acima da  reta horizontal y = k

8.A solução dentro de um período é, portanto, o intervalo aberto $(\alpha, \pi - \alpha)$, e a solução geral em $\mathbb{R}$ é a seguinte.

$$\alpha + 2n\pi < x < \pi - \alpha + 2n\pi$$

$$n \in \mathbb{Z}$$

9.Para a versão não estrita $\sin x \geq k$, os extremos são incluídos e os intervalos tornam-se fechados. Nesse caso, o valor $k = 1$ também é admissível, e o conjunto solução degenera nos pontos isolados $x = \pi/2 + 2n\pi$.

10.A inequação inversa $\sin x < k$ é resolvida pela mesma construção, sendo a solução o arco complementar, que dentro de um período é o intervalo aberto $(\pi - \alpha, 2\pi + \alpha)$.


11.Por exemplo, encontre todas as soluções reais da seguinte inequação:

$$\sin x > \frac{\sqrt{3}}{2}$$

12.O ângulo de referência é $\arcsin(\sqrt{3}/2) = \pi/3$. Como a função seno excede $\sqrt{3}/2$ no arco entre $\pi/3$ e $\pi - \pi/3 = 2\pi/3$, a solução geral é:

$$\frac{\pi}{3} + 2n\pi < x < \frac{2\pi}{3} + 2n\pi$$

$$n \in \mathbb{Z}$$


![sin x > k vale onde quer que o arco do círculo trigonométrico esteja acima da reta horizontal y = k](/diagrams/algebrica/trigonometric-inequalities-1.svg)

> 13.
> 
> Uma observação prática: resolver inequações trigonométricas na forma fechada exige familiaridade com os valores principais do seno e do cosseno nos arcos notáveis $\pi/6$, $\pi/4$, $\pi/3$ e $\pi/2$. Sem isso, o passo de $\arcsin(\sqrt{3}/2)$ para $\pi/3$ não é imediato.

## Inequações envolvendo o cosseno

14.Uma inequação da forma abaixo é tratada de modo semelhante, embora o arco relevante no círculo trigonométrico agora seja simétrico em relação ao eixo horizontal.

$$\cos x < k$$

15.Quando $k \leq -1$ a inequação não tem solução, pois $\cos x \geq -1$ para todo $x$; quando $k > 1$ ela vale para todo número real. Para $-1 < k \leq 1$, seja $\alpha = \arccos k$, que está em $[0, \pi)$. A condição $\cos x < k$ é satisfeita onde a coordenada horizontal do ponto do círculo trigonométrico fica abaixo de $k$, o que ocorre no arco que percorre o sentido anti-horário de $\alpha$ até $2\pi - \alpha$.

y α 2π-α cos x < k vale onde quer que  o arco do círculo trigonométrico esteja à  esquerda da reta vertical x = k x

16.A solução geral é enunciada da seguinte forma:

$$\alpha + 2n\pi < x < 2\pi - \alpha + 2n\pi$$

$$n \in \mathbb{Z}$$

17.Cada intervalo é centrado em $\pi + 2n\pi$ e tem raio $\pi - \alpha$, de modo que a solução admite a forma equivalente compacta $|x - \pi - 2n\pi| < \pi - \alpha$.

18.A inequação inversa $\cos x > k$ é satisfeita no arco simétrico em relação ao eixo horizontal positivo, ou seja, $-\alpha + 2n\pi < x < \alpha + 2n\pi$.


19.Por exemplo, determine o conjunto solução da inequação abaixo:

$$\cos x \leq -\frac{1}{2}$$

20.O [ângulo de referência](<../reduction-formulas-and-reference-angles/>) é $\arccos(-1/2) = 2\pi/3$. Como a inequação é não estrita, a solução em cada período é o intervalo fechado $[2\pi/3, 4\pi/3]$, e a solução geral em $\mathbb{R}$ é a seguinte.

$$\frac{2\pi}{3} + 2n\pi \leq x \leq \frac{4\pi}{3} + 2n\pi$$

$$n \in \mathbb{Z}$$


![cos x < k vale onde quer que o arco do círculo trigonométrico esteja à esquerda da reta vertical x = k](/diagrams/algebrica/trigonometric-inequalities-2.svg)

> 21.
> 
> Assim como no caso do seno discutido acima, resolver inequações de cosseno na forma fechada exige familiaridade com os valores principais do cosseno nos arcos notáveis $\pi/6$, $\pi/4$, $\pi/3$ e $\pi/2$. Sem isso, o passo de $\arccos(-1/2)$ para $2\pi/3$ não é imediato.

## Inequações envolvendo a tangente

22.A função tangente tem período $\pi$ e é estritamente crescente em cada intervalo da forma $(-\pi/2 + n\pi, \pi/2 + n\pi)$, no qual assume todos os valores reais. Como consequência, nenhuma restrição sobre $k$ é necessária, e dentro de cada um desses intervalos a inequação se reduz a uma comparação direta com o ângulo de referência $\arctan k$, que está em $(-\pi/2, \pi/2)$.

y α α+π tan x > k vale onde quer que  o arco do círculo trigonométrico esteja acima  da reta y = kx x

23.Considere a seguinte inequação:

$$\tan x > k$$

24.A solução geral é:

$$\arctan k + n\pi < x < \frac{\pi}{2} + n\pi$$

$$n \in \mathbb{Z}$$

25.O limite superior $\pi/2 + n\pi$ é uma assíntota vertical e, portanto, é sempre excluído, independentemente de a inequação ser estrita ou não. A inequação inversa $\tan x < k$ é satisfeita na parte restante de cada ramo, ou seja, $-\pi/2 + n\pi < x < \arctan k + n\pi$.


26.Por exemplo, resolva a inequação enunciada abaixo:

$$\tan x \leq -1$$

27.O ângulo de referência é $\arctan(-1) = -\pi/4$. Como a [tangente](<../tangent-and-cotangent/>) é crescente em cada ramo, a condição $\tan x \leq -1$ é satisfeita desde o extremo esquerdo de cada ramo até $-\pi/4$, inclusive. A solução geral é a seguinte.

$$-\frac{\pi}{2} + n\pi < x \leq -\frac{\pi}{4} + n\pi$$

$$n \in \mathbb{Z}$$

28.O extremo esquerdo é excluído porque a função tangente não está definida ali.


![tan x > k vale onde quer que o arco do círculo trigonométrico esteja acima da reta y = kx](/diagrams/algebrica/trigonometric-inequalities-3.svg)

## Inequações redutíveis

29.Muitas inequações trigonométricas não aparecem na forma padrão, mas podem ser reduzidas a um dos casos acima por meio de manipulação algébrica ou da aplicação de identidades trigonométricas.

30.Considere a inequação abaixo, na qual a função seno aparece dentro de uma expressão linear.

$$2\sin x - \sqrt{2} \geq 0$$

31.Isolando a função seno, obtém-se $\sin x \geq \sqrt{2}/2$. Esta agora está na forma padrão com $k = \sqrt{2}/2$ e ângulo de referência $\pi/4$, de modo que a solução geral é a seguinte.

$$\frac{\pi}{4} + 2n\pi \leq x \leq \frac{3\pi}{4} + 2n\pi$$

$$n \in \mathbb{Z}$$


32.Uma segunda classe de inequações redutíveis surge quando o argumento da função trigonométrica não é simplesmente $x$, mas uma expressão linear em $x$. Considere a seguinte inequação:

$$\sin\\!\left(2x - \frac{\pi}{3}\right) > \frac{1}{2}$$

33.Introduzindo a substituição $t = 2x - \pi/3$, a inequação torna-se:

$$\sin t > \frac{1}{2}$$

34.O ângulo de referência é $\arcsin(1/2) = \pi/6$, de modo que a solução em $t$ é:

$$\frac{\pi}{6} + 2n\pi < t < \frac{5\pi}{6} + 2n\pi$$

35.Substituindo de volta $t = 2x - \pi/3$, podemos escrever:

$$\frac{\pi}{6} + 2n\pi < 2x - \frac{\pi}{3} < \frac{5\pi}{6} + 2n\pi$$

36.Somando $\pi/3$ em todos os termos, obtém-se:

$$\frac{\pi}{2} + 2n\pi < 2x < \frac{7\pi}{6} + 2n\pi$$

37.Dividindo cada termo por 2, o que escala todas as expressões uniformemente sem alterar a direção das inequações, obtém-se o seguinte.

$$\frac{\pi}{4} + n\pi < x < \frac{7\pi}{12} + n\pi$$

$$n \in \mathbb{Z}$$

38.As soluções se repetem com período $\pi$ em vez de $2\pi$, o que é consistente com o fato de que a função $\sin(2x - \pi/3)$ tem período $\pi$.


39.Uma terceira técnica de redução se aplica quando a inequação é [quadrática](<../quadratic-equations/>) em uma função trigonométrica. Considere a seguinte:

$$2\cos^2 x - \cos x - 1 > 0$$

40.Fazendo $u = \cos x$, esta se torna a [inequação quadrática](<../quadratic-inequalities/>):

$$2u^2 - u - 1 > 0$$

41.A [fatoração](<../factoring-polynomials-ac-method/>) fornece $(2u + 1)(u - 1) > 0$, que vale quando $u < -1/2$ ou $u > 1$. Como $\cos x \leq 1$ para todo $x$ real, a condição $\cos x > 1$ nunca é satisfeita.

42.A inequação se reduz, portanto, a $\cos x < -1/2$, que é o caso padrão do cosseno com ângulo de referência $2\pi/3$, fornecendo o seguinte.

$$\frac{2\pi}{3} + 2n\pi < x < \frac{4\pi}{3} + 2n\pi$$

$$n \in \mathbb{Z}$$

## Redução por meio da identidade fundamental

43.Uma redução mais elaborada surge quando a inequação contém tanto $\sin x$ quanto $\cos^2 x$, tornando impossível uma substituição direta sem antes aplicar uma [identidade trigonométrica](<../trigonometric-identities/>). Considere a seguinte inequação:

$$\cos^2 x - \sin x - 1 > 0$$

44.Substituindo $\cos^2 x$ por $1 - \sin^2 x$ por meio da [identidade fundamental](<../pythagorean-identity/>), a expressão se reduz a uma única função trigonométrica. A inequação torna-se o seguinte.

$$1 - \sin^2 x - \sin x - 1 > 0$$

45.Simplificando, obtém-se $-\sin^2 x - \sin x > 0$, ou equivalentemente $\sin^2 x + \sin x < 0$. Fazendo $u = \sin x$, esta se torna:

$$u^2 + u < 0$$

46.que se fatora como:

$$u(u + 1) < 0$$

47.Isto vale quando $-1 < u < 0$, ou seja, quando $-1 < \sin x < 0$. A condição $\sin x < 0$ é satisfeita dentro de um período no intervalo aberto $(\pi, 2\pi)$, enquanto a condição $\sin x > -1$ exclui o ponto $x = 3\pi/2$, onde $\sin x = -1$ e a inequação estrita falha.

48.A solução geral é, portanto, a seguinte.

$$\pi + 2n\pi < x < 2\pi + 2n\pi, \quad x \neq \frac{3\pi}{2} + 2n\pi, \quad n \in \mathbb{Z}$$

## Inequações homogêneas reduzidas à tangente

49.Uma técnica adicional se aplica a inequações que são homogêneas em $\sin x$ e $\cos x$, ou seja, em que cada termo tem o mesmo grau total nas duas funções. Considere a seguinte inequação, na qual ambos os termos têm grau dois:

$$\sin^2 x - \sin x \cos x < 0$$

50.Dividir por $\cos^2 x$ converte uma inequação homogênea de grau dois em uma inequação apenas em $\tan x$. Como $\cos^2 x > 0$ onde quer que $\cos x \neq 0$, a divisão preserva a direção da inequação em cada ramo da tangente. Os pontos em que $\cos x = 0$, ou seja, $x = \pi/2 + n\pi$, devem ser examinados separadamente, pois ali a divisão não é permitida. Nesses pontos $\sin^2 x = 1$ e $\sin x \cos x = 0$, de modo que o lado esquerdo é igual a 1 e a inequação estrita falha; esses pontos, portanto, não são soluções e podem ser excluídos desde o início.

51.Dividindo tudo por $\cos^2 x$, a inequação torna-se o seguinte.

$$\frac{\sin x}{\cos x}\left(\frac{\sin x}{\cos x} - 1\right) < 0$$

52.Fazendo $u = \tan x$, esta se reduz à inequação algébrica $u(u - 1) < 0$, que vale quando $0 < u < 1$, ou seja, quando $0 < \tan x < 1$. Este é um sistema de duas inequações padrão da tangente a ser resolvido simultaneamente dentro de cada ramo da função tangente. A inequação $\tan x > 0$ é satisfeita no seguinte intervalo:

$$\left(n\pi, \frac{\pi}{2} + n\pi\right)$$

53.A inequação $\tan x < 1$ é satisfeita no seguinte intervalo:

$$\left(-\frac{\pi}{2} + n\pi, \frac{\pi}{4} + n\pi\right)$$

54.Tomando a interseção dentro de cada ramo, a solução geral é a seguinte.

$$n\pi < x < \frac{\pi}{4} + n\pi$$

$$n \in \mathbb{Z}$$

55.Como verificação rápida, o ponto $x = \pi/8$ pertence ao conjunto solução, e de fato $\sin(\pi/8) > 0$ enquanto $\sin(\pi/8) - \cos(\pi/8) < 0$, de modo que o produto é negativo, como requerido.

## Sistemas de inequações trigonométricas

56.Um sistema de inequações trigonométricas, como qualquer [sistema de inequações](<../systems-of-inequalities/>), consiste em duas ou mais inequações que devem ser satisfeitas simultaneamente. O conjunto solução é a interseção dos conjuntos solução individuais, calculada período a período.


57.Por exemplo, resolva o sistema formado pelas duas inequações abaixo:

$$\begin{cases} \sin x \geq 0 \\\\[6pt] \cos x < \dfrac{1}{2} \end{cases}$$

58.A primeira inequação, $\sin x \geq 0$, é satisfeita para cada $n \in \mathbb{Z}$ em:

$$[2n\pi, \pi + 2n\pi]$$

59.A segunda inequação, $\cos x < 1/2$, tem ângulo de referência $\arccos(1/2) = \pi/3$, e é satisfeita em:

$$\left(\frac{\pi}{3} + 2n\pi, \frac{5\pi}{3} + 2n\pi\right)$$

60.Para encontrar a interseção, basta trabalhar dentro de um único período, digamos $[0, 2\pi)$. A primeira condição restringe a atenção a $[0, \pi]$. A segunda condição nesse intervalo é satisfeita onde $x > \pi/3$. A interseção dentro de um período é, portanto, $(\pi/3, \pi]$, e a solução geral é a seguinte.

$$\frac{\pi}{3} + 2n\pi < x \leq \pi + 2n\pi$$

$$n \in \mathbb{Z}$$

O Gráfico

Conceito

A estrutura do verbete é mostrada no mapa conceitual, em que cada ramo representa um componente central e os subnós destacam as noções específicas discutidas.

Intermediário

3

Requer

0

Habilita

Os seguintes conceitos, [Seno e Cosseno](https://algebrica.org/sine-and-cosine/), [Equações Trigonométricas](https://algebrica.org/trigonometric-equations/), [Círculo Trigonométrico](https://algebrica.org/unit-circle/), são exigidos como pré-requisitos para este verbete.
