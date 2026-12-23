# Arco-seno e arco-cosseno


## Arco-seno

O arco-seno é a inversa da função seno. Dado um número \(x \in [-1, 1]\) (isto é, o conjunto de valores que a função seno pode assumir), \(\arcsin(x)\) é definido como o ângulo \(\theta\) no intervalo \([-\pi/2, \pi/2]\) cujo seno é igual a \(x\). Em geral, uma função inversa desfaz a operação da função original: se uma função \(f\) leva um valor \(x\) a um valor \(y\), então sua inversa \(f^{-1}\) leva \(y\) de volta a \(x\). A função seno recebe um ângulo e devolve um número real em \([-1, 1]\), e o arco-seno faz o contrário, devolvendo o ângulo cujo seno é igual ao valor dado. Essa relação inversa é expressa pela identidade:

\[
\sin(\arcsin(x)) = x \quad \forall \\, x \in [-1, 1]
\]

Em termos formais, a definição do arco-seno é a seguinte:

\[
\arcsin(x) = \theta \quad \iff \quad \sin(\theta) = x \quad \text{and} \quad \theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right]
\]

A restrição de \(\theta\) ao intervalo \(\left[-\pi/2, \pi/2 \right]\) é necessária porque a função seno não é injetora em todo o seu domínio. Sem essa restrição, a inversa não estaria bem definida.

![Inverse trigonometric function graphs](svg/inverse-trig-graphs.svg)

## Exemplo

Considere o cálculo de \(\arcsin\\!\left(\frac{1}{2}\right)\). Procuramos o ângulo \(\theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right]\) tal que \(\sin(\theta) = \frac{1}{2}\). Pelos valores notáveis da função seno, sabemos que:

\[
\sin\\!\left(\frac{\pi}{6}\right) = \frac{1}{2}
\]

Como \(\frac{\pi}{6}\) pertence ao intervalo \(\left[-\frac{\pi}{2}, \frac{\pi}{2}\right]\), ele satisfaz todas as condições exigidas pela definição. Concluímos que:
\[\arcsin\\!\left(\frac{1}{2}\right) = \frac{\pi}{6}\]

## Valores notáveis do arco-seno

A tabela a seguir reúne os valores notáveis de \(\arcsin(x)\) para os argumentos mais frequentes:

\[
\begin{align}
x &= -1          &\quad& \arcsin(-1) = -\pi/2 \\\\[6pt]
x &= -\sqrt{3}/2 &\quad& \arcsin(-\sqrt{3}/2) = -\pi/3 \\\\[6pt]
x &= -1/2        &\quad& \arcsin(-1/2) = -\pi/6 \\\\[6pt]
x &= 0           &\quad& \arcsin(0) = 0 \\\\[6pt]
x &= 1/2         &\quad& \arcsin(1/2) = \pi/6 \\\\[6pt]
x &= \sqrt{3}/2  &\quad& \arcsin(\sqrt{3}/2) = \pi/3 \\\\[6pt]
x &= 1           &\quad& \arcsin(1) = \pi/2
\end{align}
\]

## Arco-cosseno

O arco-cosseno é a inversa da função cosseno. Dado um número \(x \in [-1, 1]\) (isto é, o conjunto de valores que a função cosseno pode assumir), \(\arccos(x)\) é definido como o ângulo \(\theta\) no intervalo \([0, \pi]\) cujo cosseno é igual a \(x\). Assim como no arco-seno, a restrição do contradomínio a \([0, \pi]\) é necessária para garantir que a inversa esteja bem definida, pois a função cosseno não é injetora em todo o seu domínio. A identidade correspondente é:

\[
\cos(\arccos(x)) = x \quad \text{for all } x \in [-1, 1]
\]

Em termos formais, a definição do arco-cosseno é a seguinte:

\[
\arccos(x) = \theta \quad \text{if and only if} \quad \cos(\theta) = x \quad \text{and} \quad \theta \in [0, \pi]
\]

## Valores notáveis do arco-cosseno

A tabela a seguir reúne os valores notáveis de \(\arccos(x)\) para os argumentos mais frequentes:

\[
\begin{align}
x &= -1        &\quad& \arccos(-1) = \pi \\\\[6pt]
x &= -\sqrt{3}/2 &\quad& \arccos(-\sqrt{3}/2) = 5\pi/6 \\\\[6pt]
x &= -1/2      &\quad& \arccos(-1/2) = 2\pi/3 \\\\[6pt]
x &= 0         &\quad& \arccos(0) = \pi/2 \\\\[6pt]
x &= 1/2       &\quad& \arccos(1/2) = \pi/3 \\\\[6pt]
x &= \sqrt{3}/2  &\quad& \arccos(\sqrt{3}/2) = \pi/6 \\\\[6pt]
x &= 1         &\quad& \arccos(1) = 0
\end{align}
\]

## Propriedades do arco-seno e do arco-cosseno

As funções arco-seno e arco-cosseno estão relacionadas pela identidade a seguir, válida para todo \(x \in [-1, 1]\):

\[
\arcsin(x) + \arccos(x) = \frac{\pi}{2}
\]

Essa identidade reflete a natureza complementar das duas funções: como o seno e o cosseno de ângulos complementares são iguais, o ângulo cujo seno é \(x\) e o ângulo cujo cosseno é \(x\) sempre somam \(\pi/2\).


Uma segunda propriedade que vale a pena destacar diz respeito à composição de uma função com sua inversa. Uma direção é direta: aplicar o arco-seno após o seno, ou o arco-cosseno após o cosseno, recupera o valor original, desde que o argumento esteja no intervalo adequado. Formalmente:

\[
\sin(\arcsin(x)) = x \quad \forall x \in [-1, 1]
\]

\[
\cos(\arccos(x)) = x \quad \forall x \in [-1, 1]
\]

A composição na ordem oposta, no entanto, não vale em geral. Para um ângulo arbitrário \(\theta\), tem-se:

\[
\arcsin(\sin(\theta)) = \theta \quad \iff  \quad \theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right]
\]

\[
\arccos(\cos(\theta)) = \theta \quad \iff \quad \theta \in [0, \pi]
\]

> Fora desses intervalos, o arco-seno e o arco-cosseno devolvem o único representante de \(\theta\) dentro de seus respectivos contradomínios, e não o próprio \(\theta\). Essa assimetria é consequência direta das restrições de domínio impostas para tornar as inversas bem definidas, e é o que distingue uma inversa verdadeira de uma mera inversa à esquerda ou à direita.

## Funções arco-seno e arco-cosseno

A função arco-seno \(f(x) = \arcsin(x)\) associa a cada valor \(x \in [-1, 1]\) o ângulo \(\theta \in \left[-\frac{\pi}{2}, \frac{\pi}{2}\right]\) cujo seno é igual a \(x\). Seu gráfico é uma curva contínua e estritamente crescente.

* Domínio: \(x \in [-1, 1]\)
* Imagem: \(y \in [-\pi/2, \pi/2]\)
* Periodicidade: a função arco-seno não é periódica.
* Paridade: a função é ímpar, satisfazendo \(\arcsin(-x) = -\arcsin(x)\).


A função arco-cosseno \(f(x) = \arccos(x)\) associa a cada valor \(x \in [-1, 1]\) o ângulo \(\theta \in [0, \pi]\) cujo cosseno é igual a \(x\). Seu gráfico é uma curva contínua e estritamente decrescente.

* Domínio: \(x \in [-1, 1]\)
* Imagem: \(y \in [0, \pi]\)
* Periodicidade: a função arco-cosseno não é periódica.
* Paridade: a função não é ímpar nem par, mas satisfaz a identidade \(\arccos(-x) = \pi - \arccos(x)\).
