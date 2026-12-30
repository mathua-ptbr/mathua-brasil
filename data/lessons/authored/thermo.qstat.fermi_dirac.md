# Estatística de Fermi-Dirac e energia de Fermi

Mesmo no zero absoluto, os elétrons de condução em um metal ou os nêutrons em uma estrela de nêutrons não podem todos colapsar para o estado cinético mais baixo: o princípio de exclusão de Pauli os força a se empilhar um por orbital de spin até preencherem uma densa esfera de momento até um enorme corte — a **energia de Fermi** $\varepsilon_F$. Como as temperaturas de Fermi típicas dos metais excedem $10^4\text{ K}$, os elétrons à temperatura ambiente formam um fluido quântico profundamente degenerado cuja atividade térmica está confinada a uma fina casca de largura $\sim k_B T$ em torno de $\varepsilon_F$.

## Probabilidade de ocupação de Fermi-Dirac em torno de mu

A probabilidade de que um orbital de partícula única de energia $\varepsilon$ esteja ocupado à temperatura $T$ e potencial químico $\mu$ é
$$f(\varepsilon) = \frac{1}{e^{(\varepsilon - \mu)/(k_B T)} + 1}.$$
Em $\varepsilon = \mu$, $f(\mu) = 1/2$ para todo $T > 0$. Quando $T \to 0$, $f(\varepsilon)$ se afina em uma função degrau: 1 para $\varepsilon < \varepsilon_F$ e 0 para $\varepsilon > \varepsilon_F$, onde $\varepsilon_F = \mu(0)$.

## Vetor de onda de Fermi e energia de Fermi no zero absoluto

Preenchendo todos os orbitais de spin-$1/2$ ($g_s = 2$) dentro da esfera de Fermi de raio $k_F$ até a densidade de partículas $n = N/V$, obtém-se
$$k_F = (3\pi^2 n)^{1/3}, \qquad \varepsilon_F = \frac{\hbar^2 k_F^2}{2m} = \frac{\hbar^2}{2m}(3\pi^2 n)^{2/3}.$$
Dobrar a densidade de elétrons eleva $\varepsilon_F$ por $2^{2/3} \approx 1{,}587$; férmions mais pesados têm $\varepsilon_F$ menor com $n$ fixo.

## Temperatura de Fermi e simetria partícula-buraco

A **temperatura de Fermi** $T_F = \varepsilon_F / k_B$ estabelece a transição entre a degenerescência quântica ($T \ll T_F$) e o comportamento clássico ($T \gg T_F$). Além disso, a função de Fermi-Dirac obedece a uma **simetria partícula-buraco** exata em torno de $\mu$:
$$f(\mu + \Delta) + f(\mu - \Delta) = 1,$$
de modo que a probabilidade de um buraco vazio $\Delta$ abaixo de $\mu$ é igual à probabilidade de um elétron excitado $\Delta$ acima de $\mu$.

## Definição

A **energia de Fermi** $\varepsilon_F = \mu(T = 0)$ tem unidade SI $\text{J}$ (comumente expressa em $\text{eV}$), o **vetor de onda de Fermi** $k_F$ tem unidade $\text{m}^{-1}$, a **temperatura de Fermi** $T_F = \varepsilon_F / k_B$ tem unidade $\text{K}$ e a ocupação $f(\varepsilon) \in [0, 1]$ é adimensional.

## Dedução

Em $T = 0$, todo orbital de spin-$1/2$ ($g_s = 2$) com $|\mathbf{k}| \le k_F$ está ocupado ($f = 1$) e todos os outros estão vazios ($f = 0$). Usando a contagem de estados no espaço de momentos 3D $N(k_F) = g_s \frac{V k_F^3}{6\pi^2}$ com $g_s = 2$, obtém-se
$$N = \frac{V k_F^3}{3\pi^2} \implies k_F = (3\pi^2 n)^{1/3}.$$
Substituindo $k_F$ em $\varepsilon_F = \hbar^2 k_F^2/(2m)$, obtém-se $\varepsilon_F = \frac{\hbar^2}{2m}(3\pi^2 n)^{2/3}$. Para a simetria partícula-buraco,
$$f(\mu + \Delta) + f(\mu - \Delta) = \frac{1}{e^{\beta\Delta} + 1} + \frac{1}{e^{-\beta\Delta} + 1} = \frac{1}{e^{\beta\Delta} + 1} + \frac{e^{\beta\Delta}}{1 + e^{\beta\Delta}} = 1.$$

## Exemplo resolvido

Um gás de elétrons tem potencial químico $\mu = 5{,}00\text{ eV}$ à temperatura $T$ em que $k_B T = 0{,}025\text{ eV}$. Encontre $f(\varepsilon)$ em $\varepsilon = 5{,}00\text{ eV} + (0{,}025\text{ eV})\ln 9$ e encontre a energia de Fermi se a densidade $n$ aumentar por um fator de 8 a partir de um $\varepsilon_{F,1} = 3{,}0\text{ eV}$ inicial.

Em $\varepsilon - \mu = k_B T \ln 9$, $e^{\beta(\varepsilon - \mu)} = 9$, então
$$f(\varepsilon) = \frac{1}{9 + 1} = 0{,}10, \qquad f(\mu - \Delta) = 1 - 0{,}10 = 0{,}90.$$
Como $\varepsilon_F \propto n^{2/3}$, aumentar a densidade por um fator de 8 dá
$$\varepsilon_{F,2} = \varepsilon_{F,1} \cdot 8^{2/3} = 3{,}0\text{ eV} \times 4 = 12{,}0\text{ eV}.$$
Verificação dimensional: $n_2/n_1$ e $f(\varepsilon)$ são adimensionais, preservando $\text{eV}$.

## Casos limites e validade

Para $T \ll T_F$, $\mu(T) \approx \varepsilon_F[1 - \frac{\pi^2}{12}(T/T_F)^2]$ permanece quase fixo em $\varepsilon_F$. Para $T \gg T_F$, $\mu(T)$ torna-se fortemente negativo e $f(\varepsilon) \to e^{-\beta(\varepsilon - \mu)}$ recupera o gás clássico de Maxwell-Boltzmann. Para elétrons ultra-relativísticos em anãs brancas massivas ($\varepsilon = \hbar c k$), $\varepsilon_F = \hbar c (3\pi^2 n)^{1/3} \propto n^{1/3}$ em vez de $n^{2/3}$.

### Erro comum

Igualar o *potencial químico* $\mu(T)$ à *energia de Fermi* $\varepsilon_F$ em altas temperaturas ($T \gtrsim T_F$) é incorreto: $\varepsilon_F$ é uma constante fixa dependente da densidade definida em $T = 0$, enquanto $\mu(T)$ diminui com a temperatura e torna-se negativo no limite clássico.

## Conceitos relacionados

Esta aula se baseia em Bósons e férmions indistinguíveis em ensembles grande canônicos. Ela leva diretamente a Gás de Fermi degenerado e expansão de Sommerfeld.
