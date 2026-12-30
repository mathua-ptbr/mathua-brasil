> Conteúdo adaptado de [Algebrica](https://algebrica.org/power-series/), CC BY-NC 4.0

# Séries de potências

Uma **série de potências** centrada em \(x = a\) é um polinômio infinito:
\(\sum_{n=0}^{\infty} c_n (x-a)^n\). Perto do centro ela se comporta como um
polinômio; longe dele pode divergir. O conjunto onde ela converge é sempre um
intervalo (possivelmente um ponto, possivelmente a reta inteira), e dentro desse intervalo
a série define uma função infinitamente diferenciável.

## Raio de convergência

Toda série de potências tem um **raio de convergência** \(R \in [0, \infty]\): a
série converge absolutamente para \(|x - a| < R\) e diverge para
\(|x - a| > R\). Nos extremos \(x = a \pm R\) qualquer coisa pode acontecer e cada
extremo é testado separadamente. O teste da razão fornece o cálculo padrão:
\(R = \lim |c_n / c_{n+1}|\) quando o limite existe.

Exemplo: \(\sum x^n / n!\) tem \(R = \infty\) (converge para \(e^x\) em toda parte),
enquanto \(\sum n! \, x^n\) tem \(R = 0\) (converge apenas em \(x = 0\)).


![Ao longo do eixo real, a série converge para |z-z₀|<R, diverge para |z-z₀|>R, e os casos dos extremos |z-z₀|=R devem ser examinados separadamente.](/diagrams/algebrica/power-series-1.svg)

![A série de potências converge para números complexos z que satisfazem |z − z₀| < R e diverge para |z − z₀| > R, onde |z − z₀| é o módulo de z − z₀, isto é, a distância de z ao centro z₀ no plano complexo.](/diagrams/algebrica/power-series-2.svg)

## Diferenciação termo a termo

Dentro do intervalo de convergência, uma série de potências pode ser diferenciada e
integrada **termo a termo**, e a série resultante mantém o mesmo raio
\(R\). Assim, se \(f(x) = \sum c_n (x-a)^n\), então
\(f'(x) = \sum n c_n (x-a)^{n-1}\) no mesmo intervalo. O comportamento nos extremos pode
mudar: diferenciar \(\sum x^n/n^2\) (convergente em ambos os extremos) dá
\(\sum x^{n-1}/n\), que diverge em \(x = 1\).

## Conexão com a série de Taylor

Os coeficientes de uma série de potências convergente são forçados:
\(c_n = f^{(n)}(a)/n!\). Toda série de potências é a série de Taylor da
função que ela define. Reciprocamente, uma função infinitamente diferenciável não
precisa ser igual à sua série de Taylor (a clássica \(e^{-1/x^2}\) é plana em 0 mas
não nula nas proximidades); a igualdade exige estimativas do resto, não apenas a existência
das derivadas.
