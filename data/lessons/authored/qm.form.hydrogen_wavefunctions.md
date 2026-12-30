# Funções de onda radiais do hidrogênio e nós orbitais

Embora a energia não relativística do hidrogênio dependa apenas de $n$, sua nuvem eletrônica espacial — que controla a ligação química, o tamanho atômico e as transições de dipolo — depende sensivelmente tanto de $n$ quanto de $\ell$. Cada estado estacionário $\psi_{n\ell m}(r, \theta, \phi) = R_{n\ell}(r)Y_\ell^m(\theta, \phi)$ combina um polinômio de Laguerre associado com $r^\ell e^{-Zr/(n a_0)}$. Contar os nós radiais e angulares e calcular os raios médios $\langle r\rangle_{n\ell}$ revela por que os orbitais de baixo $\ell$ penetram mais profundamente perto do núcleo, enquanto as camadas se expandem quadraticamente com $n^2$.

## Funções de onda radiais e polinômios de Laguerre

As funções radiais hidrogenoides de baixo número quântico ($Z = 1$) são $R_{10} = 2 a_0^{-3/2}e^{-r/a_0}$, $R_{20} = (2a_0)^{-3/2}(2 - r/a_0)e^{-r/(2a_0)}$ e $R_{21} = \frac{1}{\sqrt{3}}(2a_0)^{-3/2}(r/a_0)e^{-r/(2a_0)}$. Apenas os orbitais $s$ ($\ell = 0$) têm densidade não nula $|\psi(0)|^2 = Z^3/(\pi n^3 a_0^3)$ no núcleo.

## Contagem de nós radiais, angulares e totais

Todo orbital de hidrogênio $(n, \ell, m)$ tem $n - 1$ superfícies nodais totais: $n_r = n - \ell - 1$ nós radiais esféricos em $r > 0$ finito, mais $\ell$ superfícies nodais angulares provenientes de $Y_\ell^m$. Orbitais circulares ($\ell = n - 1$: $1s, 2p, 3d, 4f$) têm zero nós radiais e atingem o máximo em $r_{\text{mp}} = n^2 a_0/Z$.

## Valores esperados de $r$ e tamanho do orbital

Integrando contra $P_{n\ell}(r) = r^2|R_{n\ell}(r)|^2$ obtém-se $\langle r\rangle_{n\ell} = \frac{a_0}{2Z}[3n^2 - \ell(\ell + 1)]$ e $\langle 1/r\rangle_{n\ell} = Z/(n^2 a_0)$. Com $n$ fixo, o menor $\ell$ tem raio médio $\langle r\rangle$ MAIOR, porque órbitas excêntricas permanecem mais tempo afastadas.

## Definição

Para carga nuclear $Z \in \mathbb{Z}^+$ e raio de Bohr $a_0 = 0,05292\,\mathrm{nm}$, a densidade de probabilidade radial $P_{n\ell}(r) = r^2|R_{n\ell}(r)|^2$ ($\mathrm{m^{-1}}$) obedece a $\int_0^\infty P_{n\ell}(r)\,\mathrm{d}r = 1$. As contagens de nós e as médias exatas são
$$N_{\text{radial}} = n - \ell - 1, \qquad N_{\text{angular}} = \ell, \qquad N_{\text{total}} = n - 1,$$
$$\langle r\rangle_{n\ell} = \frac{a_0}{2Z}\left[3n^2 - \ell(\ell + 1)\right], \qquad \left\langle\frac{1}{r}\right\rangle_{n\ell} = \frac{Z}{n^2 a_0}, \qquad r_{\text{mp}}(n, \ell = n - 1) = \frac{n^2 a_0}{Z}.$$

## Dedução

Para qualquer orbital circular ($\ell = n - 1$), $P_{n,n-1}(r) = |C|^2 r^{2n} e^{-2Zr/(n a_0)}$. Igualando $\mathrm{d}P/\mathrm{d}r = 0$ obtém-se
$$\left(2n - \frac{2Zr}{n a_0}\right)r^{2n-1}e^{-2Zr/(n a_0)} = 0 \implies r_{\text{mp}} = \frac{n^2 a_0}{Z}.$$
Para o $1s$ ($Z = 1$), usando $\int_0^\infty r^k e^{-2r/a_0}\,\mathrm{d}r = k!(a_0/2)^{k+1}$ obtém-se
$$\langle r\rangle_{10} = \frac{4}{a_0^3}\int_0^\infty r^3 e^{-2r/a_0}\,\mathrm{d}r = \frac{4}{a_0^3}\cdot 6\left(\frac{a_0}{2}\right)^4 = \frac{3}{2}a_0 = 1,5 a_0 > r_{\text{mp}} = a_0.$$

## Exemplo resolvido

Para o hidrogênio ($Z = 1$) no orbital $4p$ ($n = 4, \ell = 1$), encontre as contagens de nós e $\langle r\rangle_{41}/a_0$; encontre também o nó radial do $2s$.

1. Nós ($4p$): $N_{\text{radial}} = 4 - 1 - 1 = 2$, $N_{\text{angular}} = 1$ e $N_{\text{total}} = 3$.
2. Raio médio: $\langle r\rangle_{41} = \frac{a_0}{2}[3(16) - 1(2)] = 23,0\,a_0$. Verificação de unidade: comprimento ($a_0$).
3. Nó radial do $2s$: $2 - r/a_0 = 0 \implies r = 2 a_0$.

## Casos limites e validade

Para estados de Rydberg circulares de $n$ alto ($\ell = n - 1 \gg 1$), $\langle r\rangle = (a_0/Z)(n^2 + \frac{1}{2}n) \to n^2 a_0/Z$ com dispersão relativa $\sigma_r/\langle r\rangle \approx 1/\sqrt{2n} \to 0$, recuperando uma órbita de Bohr clássica bem definida. Em átomos multieletrônicos, a blindagem do caroço faz com que orbitais de baixo $\ell$ sintam um $Z_{\text{eff}}$ efetivo maior e caiam abaixo dos subníveis de $\ell$ alto ($E_{2s} < E_{2p}$).

### Erro comum

Os estudantes frequentemente contam $r = 0$ como nó radial para orbitais $p$ ou $d$, ou igualam $\langle r\rangle_{1s}$ a $r_{\text{mp}} = a_0$. Os nós radiais ocorrem estritamente em $r > 0$ finito e positivo ($n - \ell - 1$ deles), enquanto $\langle r\rangle_{1s} = 1,5 a_0$.

## Conceitos relacionados

Esta aula se baseia em Espectro de energia e degenerescência do átomo de hidrogênio e dá suporte a Teoria de perturbação degenerada e estrutura fina.
