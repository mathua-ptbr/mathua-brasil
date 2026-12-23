# Números complexos na forma exponencial

![Representação no plano complexo](svg/complex-plane.svg)

## Introdução

Embora a forma algébrica \( z = a + bi \) seja a representação mais familiar dos números complexos, uma maneira alternativa e frequentemente mais poderosa de expressá-los é por meio de sua forma exponencial:

\[z = r e^{i\theta}\]

As grandezas que aparecem nessa expressão têm o seguinte significado:

+ \( r = |z| = \sqrt{a^2 + b^2} \) é o módulo, que representa a distância de \( z \) à origem no plano complexo.

+ \( \theta = \arg(z) \) é o argumento, o ângulo em radianos entre o semieixo real positivo e o vetor que representa \( z \).

+ \( r \) e \( \theta \) mantêm suas respectivas interpretações da representação trigonométrica de um número complexo.

> O ponto \( P \) pode ser representado tanto em coordenadas retangulares \( (a, b) \) quanto em coordenadas polares \( (r, \theta) \). Essa dualidade evidencia a conexão entre as perspectivas algébrica e geométrica dos números complexos.


A equação \(z = r e^{i\theta}\) decorre diretamente da fórmula de Euler:

\[e^{i\theta} = \cos\theta + i\sin\theta\]

Essa identidade mostra que a representação exponencial é equivalente à forma trigonométrica:
\[z = r(\cos\theta + i\sin\theta)\]

A fórmula de Euler pode ser estabelecida expandindo \( e^{ix} \), \( \cos x \) e \( \sin x \) em séries de Taylor e observando que a série de \( e^{ix} \) se separa naturalmente em partes real e imaginária:
\[
e^{ix} = \sum_{n=0}^{\infty} \frac{(ix)^n}{n!} = \cos x + i\sin x
\]

> A fórmula envolve o número de Euler \( e \), uma constante fundamental da matemática. Para compreender sua origem, pode-se consultar o tópico O número de Euler como limite de uma sequência, no qual ele surge como o limite de uma sequência. Geometricamente, isso corresponde a uma reflexão de \( z \) em relação ao eixo real no plano complexo.


Dado o número complexo \( z = a + bi \), seu conjugado é definido como:

\[\overline{z} = a - bi\]

Na forma exponencial, o conjugado de \( z = r e^{i\theta} \) é obtido trocando o sinal do argumento:

\[\overline{z} = r e^{-i\theta}\]

## Como expressar um número complexo na forma exponencial

Dado um número complexo \( z = a + bi \), a conversão para a forma exponencial se dá da seguinte maneira.

+ Calcule o módulo de \( z \) de acordo com a definição:
\[r = \sqrt{a^2 + b^2}\]

+ Determine o argumento \( \theta \), isto é, o ângulo que o vetor que representa \( z \) forma com o semieixo real positivo. Quando \( a > 0 \), pode-se usar a fórmula:
\[\theta = \tan^{-1}\!\left(\frac{b}{a}\right)\]
Quando \( a \leq 0 \), o quadrante de \( z \) deve ser levado em conta para selecionar o valor correto de \( \theta \).

+ Escreva \( z \) na forma exponencial aplicando a fórmula de Euler:
\[z = r e^{i\theta}\]


O argumento de um número complexo não é determinado de forma única: se \( \theta \) é um argumento de \( z \), então \( \theta + 2k\pi \) também é, para qualquer inteiro \( k \). Mais precisamente, tem-se:

\[z = r e^{i(\theta + 2k\pi)}\]
\[k \in \mathbb{Z}\]

A representação exponencial, portanto, não é única; ela é definida a menos de \( 2\pi \). Para eliminar essa ambiguidade, convencionalmente se escolhe o argumento principal, denotado \( \text{Arg}(z) \), que satisfaz:

\[
-\pi < \text{Arg}(z) \leq \pi
\]

Salvo indicação em contrário, entende-se que o argumento é o argumento principal.

## Exemplo 1

Considere o número complexo \( z = 2 + 3i \) e sua conversão para a forma exponencial. O módulo é calculado aplicando-se a definição diretamente. Como \( a = 2 \) e \( b = 3 \), obtém-se:
\[
\begin{align}
r = |z| &= \sqrt{a^2 + b^2} \\\\[6pt]
        &= \sqrt{2^2 + 3^2} \\\\[6pt]
        &= \sqrt{4 + 9} \\\\[6pt]
        &= \sqrt{13}
\end{align}
\]
O argumento \( \theta \) é o ângulo que o vetor que representa \( z \) forma com o semieixo real positivo. Como \( a = 2 > 0 \), o número está no primeiro quadrante e a fórmula da arco-tangente se aplica sem ajuste:
\[
\theta = \tan^{-1}\!\left(\frac{b}{a}\right) = \tan^{-1}\!\left(\frac{3}{2}\right) \approx 0,98 \text{ rad}
\]

Substituindo \( r = \sqrt{13} \) e \( \theta \approx 0,98 \) na forma exponencial, o resultado é:
\[
z = \sqrt{13}\\, e^{\\,i \cdot 0,98}
\]

## Exemplo 2

Considere o número complexo \( z = -1 + i \) e sua conversão para a forma exponencial. O módulo é calculado aplicando-se a definição. Como \( a = -1 \) e \( b = 1 \), obtém-se:
\[
\begin{align}
r = |z| &= \sqrt{(-1)^2 + 1^2} \\\\[6pt]
        &= \sqrt{1 + 1} \\\\[6pt]
        &= \sqrt{2}
\end{align}
\]

O argumento exige mais cuidado. Como \( a = -1 < 0 \) e \( b = 1 > 0 \), o número está no segundo quadrante. A fórmula da arco-tangente sozinha daria:
\[
\tan^{-1}\!\left(\frac{b}{a}\right) = \tan^{-1}\!\left(\frac{1}{-1}\right) = \tan^{-1}(-1) = -\frac{\pi}{4}
\]
o que corresponde ao quarto quadrante e, portanto, está incorreto. O argumento correto é obtido somando \( \pi \):
\[
\theta = -\frac{\pi}{4} + \pi = \frac{3\pi}{4}
\]

Substituindo \( r = \sqrt{2} \) e \( \theta = \dfrac{3\pi}{4} \) na forma exponencial, o resultado é:
\[
z = \sqrt{2}\\, e^{\\,i \frac{3\pi}{4}}
\]

## Propriedades da forma exponencial

Uma das principais vantagens da forma exponencial é a simplicidade que ela confere à multiplicação, à divisão e à potenciação de números complexos. Dados dois números complexos \( z_1 = r_1 e^{i\theta_1} \) e \( z_2 = r_2 e^{i\theta_2} \), seu produto é obtido multiplicando os módulos e somando os argumentos:
\[
z_1 z_2 = r_1 r_2\\, e^{i(\theta_1 + \theta_2)}
\]

Como ilustração concreta, considere \( z_1 = 2e^{i\pi/3} \) e \( z_2 = 3e^{i\pi/6} .\) Seu produto é:
\[
z_1 z_2 = 2 \cdot 3\\, e^{i(\pi/3 + \pi/6)} = 6\\, e^{i\pi/2}
\]
O módulo do produto é 6 e seu argumento é \( \pi/2 \), correspondendo à direção da unidade imaginária no plano complexo.


De modo semelhante, desde que \( z_2 \neq 0 \), o quociente é obtido dividindo os módulos e subtraindo os argumentos:
\[
\frac{z_1}{z_2} = \frac{r_1}{r_2}\\, e^{i(\theta_1 - \theta_2)}
\]
Ambas as operações correspondem a transformações geométricas simples no plano complexo: uma dilatação e uma rotação. As potências inteiras são tratadas com igual eficiência. Para qualquer inteiro \( n \), as regras de potenciação dão diretamente:
\[
z^n = \left(r e^{i\theta}\right)^n = r^n e^{in\theta}
\]
O módulo é elevado à \( n \)-ésima potência e o argumento é multiplicado por \( n \). Aplicando a fórmula de Euler a \( e^{in\theta} \), isso é equivalente ao Teorema de De Moivre:
\[
(\cos\theta + i\sin\theta)^n = \cos(n\theta) + i\sin(n\theta)
\]
Como ilustração, elevar \( z = re^{i\theta} \) ao quadrado dá:
\[
z^2 = r^2 e^{i2\theta}
\]

O número complexo resultante tem módulo \( r^2 \) e argumento \( 2\theta \). Geometricamente, o vetor é esticado por um fator de \( r^2 \) e rotacionado para o dobro de seu ângulo original.

## Raízes na forma exponencial

A forma exponencial fornece um arcabouço natural para calcular as \( n \)-ésimas raízes de um número complexo. Dado \( z = re^{i\theta} \), as soluções da equação \(w^n = z\) são exatamente \( n \) números complexos distintos, dados por:
\[w_k = \sqrt[n]{r}\\, e^{i(\theta + 2k\pi)/n}\]
\[k = 0, 1, \ldots, n-1\]
O módulo de cada raiz é \( \sqrt[n]{r} \), enquanto os argumentos são igualmente espaçados por \( 2\pi/n \). Geometricamente, as \( n \) raízes correspondem aos vértices de um polígono regular inscrito em uma circunferência de raio \( \sqrt[n]{r} \) no plano complexo.


Como ilustração, considere as raízes cúbicas de \( z = 8 \). Escrevendo \( z = 8e^{i \cdot 0} \), tem-se \( r = 8 \) e \( \theta = 0 \), de modo que as três raízes são:

\[w_k = \sqrt[3]{8}\\, e^{i \cdot 2k\pi/3} = 2\\, e^{i \cdot 2k\pi/3}\]
\[k = 0, 1, 2\]

Explicitamente, temos:

\[
\begin{align}
w_0 &= 2e^{i \cdot 0} = 2 \\\\[6pt]
w_1 &= 2e^{i \cdot 2\pi/3} = 2\\!\left(-\frac{1}{2} + i\frac{\sqrt{3}}{2}\right) = -1 + i\sqrt{3} \\\\[6pt]
w_2 &= 2e^{i \cdot 4\pi/3} = 2\\!\left(-\frac{1}{2} - i\frac{\sqrt{3}}{2}\right) = -1 - i\sqrt{3}
\end{align}
\]

> As três raízes têm módulo igual a 2 e estão separadas por ângulos de \( 2\pi/3 \), formando os vértices de um triângulo equilátero inscrito em uma circunferência de raio 2 centrada na origem.

---

## Fórmula de Euler e identidade de Euler

A fórmula de Euler dá a relação fundamental entre a função exponencial e as funções trigonométricas:

$$e^{i\theta} = \cos\theta + i\sin\theta$$

Particularizando em \(\theta = \pi\), obtém-se a identidade de Euler:

$$e^{i\pi} + 1 = 0$$

que combina as cinco constantes fundamentais \(0, 1, i, e, \pi\) em uma única equação.

### Demonstração por séries de Taylor

Para uma variável real \(x\), as séries de Taylor são:

$$e^x = \sum_{n=0}^{\infty} \frac{x^n}{n!}, \qquad
\cos x = \sum_{n=0}^{\infty} (-1)^n \frac{x^{2n}}{(2n)!}, \qquad
\sin x = \sum_{n=0}^{\infty} (-1)^n \frac{x^{2n+1}}{(2n+1)!}$$

Substituindo \(x = i\theta\) na série exponencial:

$$e^{i\theta} = \sum_{n=0}^{\infty} \frac{(i\theta)^n}{n!}
= \sum_{k=0}^{\infty} \frac{i^{2k}\theta^{2k}}{(2k)!} + \sum_{k=0}^{\infty} \frac{i^{2k+1}\theta^{2k+1}}{(2k+1)!}$$

Como \(i^{2k} = (-1)^k\) e \(i^{2k+1} = i(-1)^k\), isso se torna:

$$e^{i\theta} = \sum_{k=0}^{\infty} (-1)^k \frac{\theta^{2k}}{(2k)!} + i\sum_{k=0}^{\infty} (-1)^k \frac{\theta^{2k+1}}{(2k+1)!}
= \cos\theta + i\sin\theta$$

### Conexão com a forma exponencial

A fórmula de Euler é a ponte entre a forma trigonométrica e a forma exponencial:

$$z = r(\cos\theta + i\sin\theta) = r e^{i\theta}$$

A forma exponencial simplifica a multiplicação, a divisão e as potências para operações sobre módulos e argumentos, tornando-se a representação mais compacta para a manipulação algébrica de números complexos.
