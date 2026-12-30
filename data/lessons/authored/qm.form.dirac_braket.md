# Espaço de Hilbert e notação bra-ket de Dirac

A mecânica quântica não amarra os estados físicos ao espaço de posição $\psi(x)$ nem ao espaço de momento $\tilde{\psi}(p)$: ambos são projeções coordenadas de um único vetor de estado abstrato em um espaço de Hilbert complexo $\mathcal{H}$. Paul Dirac introduziu a notação bra-ket para manipular kets $|\psi\rangle$, bras duais $\langle\phi|$, produtos internos $\langle\phi|\psi\rangle$ e projetores $|\phi\rangle\langle\phi|$ independentemente da base. De spins de dois níveis a funções de onda de dimensão infinita, a álgebra de Dirac converte manipulações integrais e matriciais em álgebra linear compacta.

## Kets, bras e produtos internos complexos

Cada estado é um ket $|\psi\rangle \in \mathcal{H}$ com bra dual transposto-conjugado $\langle\psi| = |\psi\rangle^\dagger$. O produto interno $\langle\phi|\psi\rangle$ é linear no ket e antilinear no bra, obedecendo a $\langle\phi|\psi\rangle = \langle\psi|\phi\rangle^*$ e $\langle\psi|\psi\rangle \ge 0$.

## Bases ortonormais, completude e produtos externos

Uma base ortonormal $\{|e_n\rangle\}$ obedece a $\langle e_m|e_n\rangle = \delta_{mn}$ e à completude $\sum_n |e_n\rangle\langle e_n| = \hat{I}$. Inserir $\hat{I}$ expande $|\psi\rangle = \sum_n c_n|e_n\rangle$ com $c_n = \langle e_n|\psi\rangle$ e representa operadores por meio de elementos de matriz $A_{mn} = \langle e_m|\hat{A}|e_n\rangle$.

## Operadores de projeção e desigualdade de Schwarz

Para $|u\rangle$ normalizado, o produto externo $\hat{P}_u = |u\rangle\langle u|$ obedece a $\hat{P}_u^\dagger = \hat{P}_u$, $\hat{P}_u^2 = \hat{P}_u$ e $\mathrm{Tr}(\hat{P}_u) = 1$. Quaisquer dois estados satisfazem a desigualdade de Cauchy-Schwarz $|\langle\phi|\psi\rangle|^2 \le \langle\phi|\phi\rangle\langle\psi|\psi\rangle$, mantendo as probabilidades de transição em $[0, 1]$.

## Definição

No espaço de Hilbert complexo $\mathcal{H}$ com produto interno da física (linear no ket, antilinear no bra), $\langle\phi|\psi\rangle = \langle\psi|\phi\rangle^*$ e $\|\psi\| = \sqrt{\langle\psi|\psi\rangle}$. Em uma base ortonormal $\{|n\rangle\}$:
$$\sum_n |n\rangle\langle n| = \hat{I}, \qquad c_n = \langle n|\psi\rangle, \qquad A_{mn} = \langle m|\hat{A}|n\rangle, \qquad |\langle\phi|\psi\rangle|^2 \le \langle\phi|\phi\rangle\langle\psi|\psi\rangle.$$

## Dedução

Para $|\phi\rangle \neq 0$, seja $|w\rangle = |\psi\rangle - \frac{\langle\phi|\psi\rangle}{\langle\phi|\phi\rangle}|\phi\rangle$. Então $0 \le \langle w|w\rangle = \langle\psi|\psi\rangle - |\langle\phi|\psi\rangle|^2/\langle\phi|\phi\rangle$, provando $|\langle\phi|\psi\rangle|^2 \le \langle\phi|\phi\rangle\langle\psi|\psi\rangle$ (igualdade se, e somente se, forem colineares). Para $\hat{P}_u = |u\rangle\langle u|$ ($\langle u|u\rangle = 1$), $\hat{P}_u^2 = |u\rangle\langle u|u\rangle\langle u| = \hat{P}_u$.

## Exemplo resolvido

Na base ortonormal $\{|1\rangle, |2\rangle, |3\rangle\}$, tome $|\phi\rangle = 2i|1\rangle + |2\rangle - 2|3\rangle$ e $|\psi\rangle = 3|1\rangle + 4i|2\rangle$. Encontre $\|\phi\|$, $\|\psi\|$, $\langle\phi|\psi\rangle$ e $P(\phi|\psi)$.

1. Normas: $\langle\phi|\phi\rangle = 4 + 1 + 4 = 9$ ($\|\phi\| = 3$) e $\langle\psi|\psi\rangle = 9 + 16 = 25$ ($\|\psi\| = 5$).
2. Bra conjugado $\langle\phi| = -2i\langle 1| + \langle 2| - 2\langle 3|$: $\langle\phi|\psi\rangle = (-2i)(3) + (1)(4i) + 0 = -2i$.
3. Probabilidade de transição: $P(\phi|\psi) = |-2i|^2/(9 \times 25) = 4/225 \approx 0,0178 \in [0, 1]$.

## Casos limites e validade

Quando $|\phi\rangle = e^{i\gamma}|\psi\rangle$, $P(\phi|\psi) = 1$; quando $\langle\phi|\psi\rangle = 0$, $P = 0$. Kets contínuos impróprios $|x\rangle, |p\rangle$ obedecem à normalização de Dirac-delta $\langle x|x'\rangle = \delta(x - x')$ e $\int |x\rangle\langle x|\,\mathrm{d}x = \hat{I}$ dentro de espaços de Hilbert equipados.

### Erro comum

O deslize mais comum é esquecer de conjugar os coeficientes complexos ao transformar um ket em bra. Escrever $\langle\phi| = 2i\langle 1|$ em vez de $-2i\langle 1|$ quebra a positividade definida e produz produtos internos errados.

## Conceitos relacionados

Esta aula se apoia em Estados estacionários e a equação de Schrödinger independente do tempo e em Produtos internos e ortogonalidade. Ela leva diretamente a Operadores hermitianos e medição espectral.
