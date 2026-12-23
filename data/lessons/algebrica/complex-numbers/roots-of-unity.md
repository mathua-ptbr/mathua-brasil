# Raízes da unidade


## Definição

Dado um número inteiro positivo \(n\), uma raiz da unidade de ordem \(n\) é um número complexo \(z\) que satisfaz a equação \[ z^n = 1 \]

Existem exatamente \(n\) tais números no plano complexo, e eles podem ser descritos com total explicitude usando a fórmula de Euler, que afirma que:
\[
e^{i\theta} = \cos\theta + i\,\sin\theta
\]
para qualquer \(\theta\) real. A existência de exatamente \(n\) soluções decorre do Teorema Fundamental da Álgebra: o polinômio \(z^n - 1\) tem grau \(n\) e, portanto, admite no máximo \(n\) raízes em \(\mathbb{C}\), e pode-se verificar diretamente que todos os \(n\) candidatos construídos abaixo são distintos.

Para obter a forma explícita das raízes, escreve-se um número complexo de módulo unitário como \(z = e^{i\theta}\) e impõe-se a condição \(e^{in\theta} = 1\). Como a exponencial complexa é periódica de período \(2\pi\), isso exige \(n\theta = 2\pi k\) para algum inteiro \(k\), o que dá \(\theta = 2\pi k/n\). À medida que \(k\) percorre quaisquer \(n\) inteiros consecutivos, os valores resultantes de \(\theta\) produzem \(n\) pontos distintos sobre a circunferência unitária. É costume tomar \(k = 0, 1, \ldots, n-1\), o que fornece as \(n\)-ésimas raízes da unidade na forma:

\[z_k = e^{2\pi i k/n}\]
\[k = 0, 1, \ldots, n-1\]

Expandindo pela fórmula de Euler, cada raiz pode ser escrita em coordenadas retangulares como:

\[
z_k = \cos\!\left(\frac{2\pi k}{n}\right) + i\,\sin\!\left(\frac{2\pi k}{n}\right)
\]

Para \(k = 0\) recupera-se \(z_0 = 1\), que é sempre uma raiz, independentemente de \(n\). Quando \(n = 2\), as duas raízes são 1 e \(-1\). Quando \(n = 4\), as quatro raízes são \(1, i, -1, -i\), que são familiares da aritmética dos inteiros gaussianos. Para \(n\) geral, as raízes vêm em pares conjugados: como os argumentos \(2\pi k/n\) e \(2\pi(n-k)/n\) somam \(2\pi\), tem-se \(z_{n-k} = \overline{z_k}\).

## Estrutura de grupo

O conjunto \(\mu_n\) de todas as \(n\)-ésimas raízes da unidade, munido da operação de multiplicação de números complexos, forma um grupo. A propriedade de fechamento vale porque \(z_j \cdot z_k = e^{2\pi i(j+k)/n}\), que é novamente uma \(n\)-ésima raiz da unidade, já que:

\[(z_j z_k)^n = z_j^n z_k^n = 1\]

O elemento neutro é \(z_0 = 1\), e o inverso de \(z_k\) é \(z_{n-k}\), que coincide com o conjugado complexo \(\overline{z_k}\), pois \(|z_k| = 1\). Mais precisamente, tem-se:

\[
z_j \cdot z_k = z_{(j+k) \bmod n}
\]

Isso mostra que \(\mu_n\) é um grupo cíclico de ordem \(n\), gerado pelo único elemento \(z_1 = e^{2\pi i/n}.\) Toda outra raiz é uma potência de \(z_1\), pois \(z_k = z_1^k\). Esse grupo é isomorfo a \(\mathbb{Z}/n\mathbb{Z}\) sob adição módulo \(n\), com o isomorfismo dado explicitamente por \(z_k \mapsto k\).

Em particular, \(\mu_n\) é abeliano, e sua estrutura de subgrupos espelha a de \(\mathbb{Z}/n\mathbb{Z}\): para cada divisor \(d\) de \(n\), existe um único subgrupo de ordem \(d\), a saber, \(\mu_d\), que se imerge naturalmente em \(\mu_n\).

> O isomorfismo com \(\mathbb{Z}/n\mathbb{Z}\) é dado explicitamente por \(z_k \mapsto k\), e preserva a operação do grupo no sentido de que a multiplicação de raízes corresponde à adição dos índices módulo \(n\). Como \(\mathbb{Z}/n\mathbb{Z}\) é abeliano, \(\mu_n\) também é: a ordem em que duas raízes são multiplicadas é irrelevante, pois \(z_j z_k = z_k z_j\) decorre imediatamente da comutatividade da adição entre os expoentes.

## Interpretação geométrica

No plano complexo, as \(n\)-ésimas raízes da unidade estão localizadas nos vértices de um \(n\)-ágono regular inscrito na circunferência unitária, com um vértice fixo no ponto 1 do eixo real. Os vértices são igualmente espaçados, com uma separação angular de \(2\pi/n\) radianos entre quaisquer duas raízes consecutivas.

Essa regularidade geométrica é consequência direta do espaçamento uniforme dos argumentos \(2\pi k/n\). À medida que \(k\) aumenta uma unidade, o ponto correspondente na circunferência unitária avança um ângulo fixo. Os casos \(n = 3, 4, 6\) são particularmente naturais, pois os polígonos regulares correspondentes ladrilham o plano. Para \(n = 3\), por exemplo, obtém-se um triângulo equilátero, com vértices em:

\begin{align}
z_0 &= 1 \\[6pt]
z_1 &= e^{2\pi i/3} = -\frac{1}{2} + \frac{\sqrt{3}}{2}\,i \\[6pt]
z_2 &= e^{4\pi i/3} = -\frac{1}{2} - \frac{\sqrt{3}}{2}\,i
\end{align}


![Os vértices estão sobre a circunferência unitária e são separados por ângulos centrais iguais de 2π/3 entre raios consecutivos.](/diagrams/algebrica/roots-of-unity-1.svg)

> Para \(n = 6\), as seis raízes são os vértices de um hexágono regular, e incluem como subconjunto as raízes para \(n = 2\) e \(n = 3\), o que reflete as divisibilidades \(2 \mid 6\) e \(3 \mid 6\) e as inclusões de subgrupos correspondentes \(\mu_2, \mu_3 \subset \mu_6\).

## Raízes primitivas

Uma raiz da unidade \(z_k \in \mu_n\) é chamada primitiva se sua ordem no grupo é exatamente \(n\), ou seja, se \(z_k^m \neq 1\) para todo inteiro positivo \(m < n\). Equivalentemente, \(z_k\) é um gerador de \(\mu_n\): todo elemento do grupo pode ser expresso como uma potência de \(z_k\). Como \(z_k = z_1^k\), a ordem de \(z_k\) no grupo cíclico \(\mu_n\) é \(n / \gcd(k, n)\). Portanto, \(z_k\) é primitiva se e somente se \(\gcd(k, n) = 1\).

O número de \(n\)-ésimas raízes da unidade primitivas é, consequentemente, igual ao número de inteiros em \(\{1, 2, \ldots, n\}\) que são coprimos com \(n\), que é, por definição, a função totiente de Euler \(\varphi(n)\).

Por exemplo, quando \(n = 6\), tem-se \(\varphi(6) = 2\), e as raízes primitivas são \(z_1 = e^{\pi i/3}\) e \(z_5 = e^{5\pi i/3}\), correspondentes a \(k = 1\) e \(k = 5\). Quando \(n\) é primo, toda raiz exceto \(z_0 = 1\) é primitiva, pois \(\gcd(k, n) = 1\) para todo \(k \in \{1, \ldots, n-1\}\), e, consequentemente, \(\varphi(n) = n - 1\). Se \(\zeta\) é qualquer \(n\)-ésima raiz da unidade primitiva, então o conjunto completo \(\mu_n\) pode ser recuperado como:

\[\{1, \zeta, \zeta^2, \ldots, \zeta^{n-1}\}\]

Isso faz da escolha da raiz primitiva uma questão de convenção, e não de substância matemática, já que todas as raízes primitivas geram o mesmo grupo.

## Soma das raízes

A soma de todas as \(n\)-ésimas raízes da unidade é nula para todo \(n \geq 2\). Para ver isso, observe que o polinômio \(z^n - 1\) se fatora completamente sobre \(\mathbb{C}\) como:

\[
z^n - 1 = (z - z_0)(z - z_1)\cdots(z - z_{n-1})
\]

Expandindo o lado direito e comparando o coeficiente de \(z^{n-1}\) em ambos os lados, verifica-se que esse coeficiente é zero à esquerda e igual a \(-(z_0 + z_1 + \cdots + z_{n-1})\) à direita. Segue que:

\[
\sum_{k=0}^{n-1} z_k = 0
\]

Uma verificação alternativa usa a fórmula da série geométrica: como \(z_1 \neq 1\) quando \(n \geq 2\), tem-se:

\[
\sum_{k=0}^{n-1} z_1^k = \frac{z_1^n - 1}{z_1 - 1} = \frac{1 - 1}{z_1 - 1} = 0
\]

Geometricamente, esse resultado afirma que o baricentro dos vértices de um \(n\)-ágono regular inscrito na circunferência unitária coincide com a origem, o que é geometricamente evidente por simetria.

## Produto das raízes

O produto de todas as \(n\)-ésimas raízes da unidade é dado pela identidade a seguir. Como o
termo constante de \(z^n - 1\) é \(-1\) e o coeficiente líder é 1, comparando
coeficientes na fatoração:

\[
z^n - 1 = (z - z_0)(z - z_1)\cdots(z - z_{n-1})
\]

obtém-se:

\[
\prod_{k=0}^{n-1} z_k = (-1)^{n+1}
\]

Esse resultado é consequência direta das relações de Girard, que relacionam os coeficientes de um polinômio aos polinômios simétricos elementares de suas raízes. Por exemplo, quando \(n = 2\), as raízes são 1 e \(-1\), cujo produto é \(-1 = (-1)^3\), e quando \(n = 3\), as raízes são as três raízes cúbicas da unidade, cujo produto é \(1 = (-1)^4\).

## Polinômios ciclotômicos

As \(n\)-ésimas raízes da unidade primitivas são precisamente as raízes do \(n\)-ésimo polinômio ciclotômico \(\Phi_n(x)\), definido como o polinômio mônico cujas raízes são exatamente as \(n\)-ésimas raízes da unidade primitivas. Temos:

\[
\Phi_n(x) = \prod_{\substack{k=1 \\ \gcd(k,\,n)=1}}^{n} \left(x - e^{2\pi i k/n}\right)
\]

O grau de \(\Phi_n(x)\) é \(\varphi(n)\). Os primeiros exemplos são os seguintes: \(\Phi_1(x) = x - 1\), \(\Phi_2(x) = x + 1\), \(\Phi_3(x) = x^2 + x + 1\) e \(\Phi_4(x) = x^2 + 1\). Uma identidade importante conecta os polinômios ciclotômicos à fatoração de \(z^n - 1\): como toda \(n\)-ésima raiz da unidade é uma \(d\)-ésima raiz primitiva para exatamente um divisor \(d\) de \(n\), tem-se:

\[
z^n - 1 = \prod_{d \mid n} \Phi_d(z)
\]

Essa identidade permite calcular polinômios ciclotômicos recursivamente. Um teorema fundamental da teoria algébrica dos números afirma que \(\Phi_n(x)\) é irredutível sobre \(\mathbb{Q}\) para todo inteiro positivo \(n\): isso é tratado em detalhe no verbete dedicado aos polinômios ciclotômicos.
