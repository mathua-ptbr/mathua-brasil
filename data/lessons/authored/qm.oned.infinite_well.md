# Poço quadrado infinito e energias quantizadas

O poço quadrado infinito — uma partícula presa entre duas paredes impenetráveis separadas por uma largura $L$ — é o modelo de estado ligado exatamente solúvel mais simples da mecânica quântica. Ele captura a física central dos elétrons $\pi$ deslocalizados em moléculas conjugadas e dos portadores em poços quânticos semicondutores. Impor $\psi(0) = \psi(L) = 0$ quantiza as ondas estacionárias de de Broglie em níveis de energia discretos $E_n = n^2\pi^2\hbar^2/(2 m L^2)$, exibindo energia de ponto zero, espaçamento quadrático entre níveis, paridade alternada e autoestados ortonormais completos.

## Energias quantizadas e espectros de transição

Dentro de $0 < x < L$ ($V = 0$), a quantização de onda estacionária $k_n L = n\pi$ ($n = 1, 2, 3, \dots$) fornece $E_n = n^2 E_1$ com $E_1 = \pi^2\hbar^2/(2mL^2) = h^2/(8mL^2) > 0$. O espaçamento entre níveis adjacentes cresce linearmente como $E_{n+1} - E_n = (2n + 1)E_1$, enquanto uma transição $n_i \to n_f$ emite energia de fóton $\Delta E = (n_i^2 - n_f^2)E_1$.

## Autofunções normalizadas, nós e paridade

Os autoestados normalizados em $[0, L]$ são $\psi_n(x) = \sqrt{2/L}\sin(n\pi x/L)$. O estado $\psi_n$ tem $n - 1$ nós internos em $x = jL/n$ ($j = 1, \dots, n - 1$) e $n$ antinós; em relação ao ponto médio $L/2$, $n$ ímpar tem paridade par e $n$ par tem paridade ímpar.

## Valores esperados e probabilidades de intervalo

Por simetria, todo autoestado satisfaz $\langle x\rangle = L/2$ e $\langle p\rangle = 0$, com $\langle p^2\rangle = (n\pi\hbar/L)^2$ e $\langle x^2\rangle = L^2[\frac{1}{3} - \frac{1}{2n^2\pi^2}]$. Integrar $(2/L)\sin^2(n\pi x/L)$ fornece probabilidades de intervalo exatas, como $P(0 \le x \le L/2) = 1/2$ para todo $n$.

## Definição

Defina $V(x) = 0$ para $0 < x < L$ ($L > 0$, unidade $\mathrm{m}$) e $V(x) = +\infty$ caso contrário. Para massa $m > 0$ ($\mathrm{kg}$) e extremidades de Dirichlet $\psi(0) = \psi(L) = 0$, os autovalores ($n \in \mathbb{Z}^+$, $\mathrm{J}$ ou $\mathrm{eV}$) e as autofunções ($\mathrm{m^{-1/2}}$) são
$$E_n = \frac{n^2 \pi^2 \hbar^2}{2 m L^2} = n^2 E_1, \qquad \psi_n(x) = \sqrt{\frac{2}{L}}\sin\!\left(\frac{n\pi x}{L}\right) \quad (0 \le x \le L).$$

## Dedução

Dentro de $(0, L)$, $\psi'' + k^2\psi = 0$ ($k = \sqrt{2mE}/\hbar > 0$) tem solução geral $\psi(x) = A\sin(kx) + B\cos(kx)$. A continuidade com $\psi = 0$ fora força $B = 0$ em $x = 0$ e $A\sin(kL) = 0$ em $x = L$. Soluções não triviais exigem $kL = n\pi$ ($n = 1, 2, \dots$), fornecendo $E_n = \hbar^2 k_n^2/(2m) = n^2\pi^2\hbar^2/(2mL^2)$. Normalizar $|A|^2\int_0^L\sin^2(n\pi x/L)\,\mathrm{d}x = |A|^2(L/2) = 1$ fornece $A = \sqrt{2/L}$.

## Exemplo resolvido

Um elétron em um poço infinito unidimensional ($L = 1,00\,\mathrm{nm}$) tem $E_1 = 0,376\,\mathrm{eV}$. Encontre $E_3$, a energia do fóton na transição $3 \to 1$ e $P(0 \le x \le L/4)$ no estado fundamental.

1. Energia $E_3 = 9(0,376) = 3,384\,\mathrm{eV}$; transição $\Delta E = (9 - 1)(0,376) = 3,008\,\mathrm{eV}$. Verificação de unidades: $n^2$ adimensional vezes $\mathrm{eV}$ dá $\mathrm{eV}$.
2. Probabilidade de intervalo no estado fundamental:
$$P\left(0 \le x \le \frac{L}{4}\right) = \frac{2}{L}\int_0^{L/4}\sin^2\!\left(\frac{\pi x}{L}\right)\mathrm{d}x = \frac{1}{4} - \frac{1}{2\pi} \approx 0,0908.$$

## Casos limites e validade

Quando $n \to \infty$ (princípio da correspondência), $\langle x^2\rangle = L^2(\frac{1}{3} - \frac{1}{2n^2\pi^2}) \to L^2/3$ coincide com uma densidade clássica uniforme $1/L$, enquanto $\Delta E/E_n \approx 2/n \to 0$. Quando $L \to \infty$, $E_1 \to 0$ recupera o contínuo livre. Poços quânticos reais com barreira finita vazam exponencialmente para as paredes e suportam apenas um número finito de estados ligados.

### Erro comum

Os estudantes frequentemente indexam o estado fundamental como $n = 0$ (o que dá $\psi \equiv 0$) ou assumem probabilidade uniforme, de modo que $P(0 \le x \le L/4) = 0,25$. Como $\psi_1$ tem pico em $L/2$ e se anula nas paredes, o quarto externo contém apenas $9,1\%$ da probabilidade.

## Conceitos relacionados

Esta aula se baseia em Estados estacionários e a equação de Schrödinger independente do tempo e em Ondas estacionárias e harmônicos de contorno. Ela leva diretamente a Poço quadrado finito e paridade de estados ligados e a Autofunções analíticas do oscilador harmônico quântico.
