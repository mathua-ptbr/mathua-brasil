# Integrais elípticas

As integrais elípticas surgem quando comprimentos de arco e períodos não podem ser escritos com funções elementares. As duas integrais completas de Legendre são as mais comuns.

## A primeira espécie

A integral elíptica completa de primeira espécie é
\[
K(k)=\int_0^{\pi/2}\frac{d\theta}{\sqrt{1-k^2\sin^2\theta}}.
\]
O parâmetro \(k\) é o módulo. Em \(k=0\) o integrando é 1 e \(K(0)=\pi/2\). À medida que \(k\) se aproxima de 1, a integral cresce sem limite.

A série de Maclaurin é
\[
K(k)=\frac{\pi}{2}\sum_{n=0}^{\infty}\left(\frac{(2n)!}{2^{2n}(n!)^2}\right)^2k^{2n}.
\]
Os primeiros coeficientes são 1, \(1/4\), \(9/64\) e \(25/256\). A série converge para \(|k|<1\).

## A segunda espécie

A integral elíptica completa de segunda espécie é
\[
E(k)=\int_0^{\pi/2}\sqrt{1-k^2\sin^2\theta}\,d\theta.
\]
Ela mede o quarto do comprimento da circunferência de uma elipse com excentricidade \(k\). Em \(k=0\) ela é igual a \(\pi/2\), e em \(k=1\) ela é igual a 1.

Sua série é
\[
E(k)=\frac{\pi}{2}\left[1-\sum_{n=1}^{\infty}\left(\frac{(2n)!}{2^{2n}(n!)^2}\right)^2\frac{k^{2n}}{2n-1}\right].
\]
Os coeficientes são negativos após o termo constante. A primeira correção é \(-k^2/4\), a segunda é \(-3k^4/64\).

## A média aritmético-geométrica

A média aritmético-geométrica fornece uma maneira de convergência rápida para calcular \(K\). Comece com \(a_0=1\) e \(b_0=\sqrt{1-k^2}\). Itere
\[
a_{n+1}=\frac{a_n+b_n}{2},\qquad b_{n+1}=\sqrt{a_nb_n}.
\]
Ambas as sequências convergem para o mesmo limite, a MAG. Então
\[
K(k)=\frac{\pi}{2\,\mathrm{AGM}(1,\sqrt{1-k^2})}.
\]
Cada iteração aproximadamente dobra o número de dígitos corretos. Dez iterações costumam ser suficientes para dez casas decimais.
