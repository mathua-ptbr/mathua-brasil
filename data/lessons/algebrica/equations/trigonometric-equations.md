> Conteúdo adaptado de [Algebrica](https://algebrica.org/trigonometric-equations/), CC BY-NC 4.0

As equações trigonométricas são [equações](<../equations>) nas quais a incógnita aparece como argumento de funções trigonométricas. Existem vários tipos dessas equações, cada um com seu método de resolução correspondente, conforme descrito a seguir. Nesta primeira parte, exploraremos como resolver equações trigonométricas simples da forma:

\[\sin(x) = m, \quad \cos(x) = m , \quad \tan(x) = m, \quad … \]

bem como equações do tipo:

\[\sin[f(x)], \quad \cos[f(x)], \quad \tan[f(x)], \quad … \]

e assim por diante.


## Equações trigonométricas simples

Comecemos pelos casos mais simples. Considere, por exemplo, equações que envolvem uma única função trigonométrica da forma:

\[\sin(x) = m \tag{1}\]

Para resolver essa equação, precisamos determinar todos os ângulos \( x \) cujo [seno](<../sine-and-cosine>) é igual a \( m \). Como a função seno está definida no intervalo \( -1 \leq m \leq 1 \), essa restrição deve ser satisfeita; caso contrário, a equação não tem soluções reais e é considerada impossível. No [círculo trigonométrico](<../unit-circle>), podemos visualizar essa equação traçando uma reta horizontal em \( y = m \) que intersecta o círculo em dois pontos no primeiro e no segundo quadrantes, desde que \( -1 \leq m \leq 1 \).

![](/diagrams/algebrica/trigonometric-equations-1.png)

Esses pontos de interseção correspondem a dois ângulos:

\[x = \alpha \quad \text{and} \quad x = \pi - \alpha \]

onde \( \alpha \) é o ângulo de referência que satisfaz \( \sin(\alpha) = m \) no intervalo principal \( [0, \pi] \). Como a função seno é periódica de período \( 2\pi \), a solução geral pode ser escrita como:

\[x = \alpha + 2k\pi, \quad x = \pi - \alpha + 2k\pi, \quad k \in \mathbb{Z} \]

onde \( k \) é um [número inteiro](<../integers/>) qualquer, o que leva em conta a natureza periódica da [função seno](<../sine-function>).


Por exemplo, queremos resolver a equação \(\cos x = 1/2\) no intervalo \( [0, 2\pi] \). Vamos traçar uma reta no valor \(1/2\) no gráfico da [função cosseno](<../cosine-function>).

![](/diagrams/algebrica/trigonometric-equations-2.png)

A partir dos valores conhecidos de [cosseno](<../sine-and-cosine>), lembramos que:

\[\cos\left(\frac{\pi}{3}\right) = \frac{1}{2} \]

Como o cosseno é positivo no primeiro e no quarto quadrantes, as duas soluções dentro do intervalo dado são:

\[x_1 = \frac{\pi}{3}, \quad x_2 = \frac{5\pi}{3} \]


Vamos agora tentar resolver a equação \( \tan x = 2 \). Vamos traçar uma reta no valor 2 no gráfico da [função tangente](<../tangent-function>).

![](/diagrams/algebrica/trigonometric-equations-3.png)

Para determinar as soluções, primeiro identificamos o ângulo principal \( x \) tal que:

\[\tan x = 2\]

Como a função tangente é periódica de período \( \pi \), a solução geral é:

\[x = \arctan(2) + k\pi, \quad k \in \mathbb{Z} \]

onde \( k \) é um número inteiro qualquer, representando todas as soluções possíveis.

Quando o valor da tangente não é um dos comumente usados, podemos aplicar o arco-tangente, a inversa da tangente, para determinar o ângulo principal. Essa abordagem nos permite calcular o ângulo correspondente diretamente, sem depender dos valores padrão da tangente. O mesmo princípio se aplica às outras funções trigonométricas inversas, como [arco-seno](<../arcsine-and-arccosine>) e [arco-cosseno](<../arcsine-and-arccosine>), que nos permitem encontrar os respectivos ângulos para quaisquer valores dados de seno ou cosseno.


## Equações trigonométricas resolvíveis por substituição

Outro exemplo de equações trigonométricas são aquelas geralmente resolvidas por substituição e que têm a forma:

\[\sin[f(x)] = m \tag{2} \]

Para resolver uma equação desse tipo, primeiro certifique-se de que \( m \) está no intervalo \([-1,1]\), que é o intervalo válido para a função seno. Em seguida, aplique uma substituição a \( f(x) \) para simplificar a equação e resolvê-la mais facilmente. Por exemplo, considere a equação

\[\sin(2x) = \frac{1}{2} \]

Como \(1/2\) está dentro do intervalo válido, igualamos \(2x\) aos ângulos cujo seno é \(1/2\). Sabemos que, se \(\sin(u) = 1/2\), então:

\[u = \frac{\pi}{6} + 2\pi k \quad \text{or} \quad u = \frac{5\pi}{6} + 2\pi k, \quad k \in \mathbb{Z} \]

Substituindo \(u = 2x\) nessas expressões, obtemos:

\[2x = \frac{\pi}{6} + 2\pi k \quad \text{or} \quad 2x = \frac{5\pi}{6} + 2\pi k \]

Dividindo ambas as equações por 2, as soluções para \( x \) são:

\[x = \frac{\pi}{12} + \pi k \quad \text{or} \quad x = \frac{5\pi}{12} + \pi k, \quad k \in \mathbb{Z} \]


## Exemplo

Resolva a equação:

\[\cos(3x + 2) = \frac{1}{\sqrt{2}} \]


Primeiro lembramos que \( \cos u = \frac{1}{\sqrt{2}} \) tem soluções em

\[u= \frac{\pi}{4} + 2k\pi \quad \text{or} \quad u = -\frac{\pi}{4} + 2k\pi, \quad k \in \mathbb{Z}. \]

Igualando \( 3x + 2 \) a essas soluções, obtemos as duas equações:

\[3x + 2 = \frac{\pi}{4} + 2k\pi \]

\[3x + 2 = -\frac{\pi}{4} + 2k\pi \]


Subtraindo 2 de ambos os lados:

\[3x = \frac{\pi}{4} - 2 + 2k\pi \]

\[3x = -\frac{\pi}{4} - 2 + 2k\pi \]

Dividindo tudo por 3, encontramos:

\[x = \frac{\pi}{12} - \frac{2}{3} + \frac{2k\pi}{3} \]

\[x = -\frac{\pi}{12} - \frac{2}{3} + \frac{2k\pi}{3}, \quad k \in \mathbb{Z} \]

Assim, as soluções gerais podem ser escritas como:

\[x = \frac{\pi - 8}{12} + \frac{2k\pi}{3} \]

\[x = \frac{-\pi - 8}{12} + \frac{2k\pi}{3}, \quad k \in \mathbb{Z} \]

Estas representam todos os valores possíveis de \( x \) que satisfazem a equação dada.
