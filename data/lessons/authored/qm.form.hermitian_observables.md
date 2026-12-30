# Operadores hermitianos e medição espectral

Todo observável físico mensurável — energia, posição, momento, momento angular ou spin — deve fornecer números reais no laboratório e distinguir de forma clara resultados mutuamente exclusivos. Na mecânica quântica, os observáveis são representados por operadores hermitianos (autoadjuntos) $\hat{A} = \hat{A}^\dagger$ no espaço de Hilbert. A hermiticidade garante autovalores reais, autoestados ortogonais para autovalores distintos e uma decomposição espectral completa que determina probabilidades, valores esperados e projeção pós-medição.

## Hermiticidade, autovalores reais e autoestados ortogonais

O adjunto obedece a $\langle\phi|\hat{A}^\dagger\psi\rangle = \langle\hat{A}\phi|\psi\rangle$ (transposta conjugada da matriz $(A^\dagger)_{mn} = A_{nm}^*$). Quando $\hat{A}^\dagger = \hat{A}$, qualquer par autovalor-autoestado $\hat{A}|a\rangle = a|a\rangle$ tem $a \in \mathbb{R}$ real e autovalores distintos dão $\langle a_1|a_2\rangle = 0$.

## Decomposição espectral e estatística de medição

Pelo teorema espectral, $\hat{A} = \sum_n a_n \hat{P}_n$ com autoprojetores ortogonais $\hat{P}_n$. Medir $\hat{A}$ em $|\psi\rangle$ normalizado fornece $a_n$ com probabilidade $P(a_n) = \langle\psi|\hat{P}_n|\psi\rangle$, média $\langle\hat{A}\rangle = \sum_n a_n P(a_n)$ e variância $(\Delta A)^2 = \langle\hat{A}^2\rangle - \langle\hat{A}\rangle^2$.

## Projeção pós-medição e medições repetidas

Após uma medição ideal retornar $a_n$, o estado se atualiza para $|\psi'\rangle = \hat{P}_n|\psi\rangle/\sqrt{\langle\psi|\hat{P}_n|\psi\rangle}$. Repetir a mesma medição imediatamente retorna $a_n$ com probabilidade 1.

## Definição

Um operador hermitiano satisfaz $\hat{A} = \hat{A}^\dagger$ ($A_{mn} = A_{nm}^*$). Com autovalores reais $a_n$ (unidade de $A$) e projetores $\hat{P}_n$ ($\hat{P}_m\hat{P}_n = \delta_{mn}\hat{P}_n$, $\sum_n\hat{P}_n = \hat{I}$):
$$\hat{A} = \sum_n a_n \hat{P}_n, \qquad P(a_n) = \langle\psi|\hat{P}_n|\psi\rangle, \qquad \langle\hat{A}\rangle = \langle\psi|\hat{A}|\psi\rangle, \qquad \Delta A = \sqrt{\langle\hat{A}^2\rangle - \langle\hat{A}\rangle^2}.$$

## Dedução

Para $\hat{A} = \hat{A}^\dagger$ com $\hat{A}|a_j\rangle = a_j|a_j\rangle$, calcular $\langle a_1|\hat{A}|a_2\rangle$ agindo à direita e à esquerda fornece $(a_2 - a_1^*)\langle a_1|a_2\rangle = 0$. Tomando $|a_1\rangle = |a_2\rangle \neq 0$ força $a_1 \in \mathbb{R}$; para $a_1 \neq a_2$ força $\langle a_1|a_2\rangle = 0$.

## Exemplo resolvido

Considere o operador hermitiano $A = \begin{pmatrix} 5 & 4i \\ -4i & 5 \end{pmatrix}\,\mathrm{eV}$ e $|\psi\rangle = \frac{1}{5}\binom{3}{4}$. Encontre os autovalores, $\langle A\rangle$ e $\Delta A$.

1. Autovalores: $(5 - \lambda)^2 - 16 = 0 \implies \lambda_\pm = 9, 1\,\mathrm{eV}$.
2. Valor esperado: $A|\psi\rangle = \frac{1}{5}\binom{15 + 16i}{20 - 12i} \implies \langle A\rangle = (45 + 80)/25 = 5,0\,\mathrm{eV}$.
3. Dispersão: $A^2 = \begin{pmatrix} 41 & 40i \\ -40i & 41 \end{pmatrix}$ dá $\langle A^2\rangle = 41\,\mathrm{eV^2}$ e $\Delta A = \sqrt{41 - 25} = 4,0\,\mathrm{eV}$.

## Casos limites e validade

Em um autoestado $|a_k\rangle$, $P(a_k) = 1$, $\langle\hat{A}\rangle = a_k$ e $\Delta A = 0$. Para autovalores degenerados, a medição projeta sobre todo o autoespaço via $\hat{P}_n$. Um produto $\hat{A}\hat{B}$ de operadores hermitianos é hermitiano se, e somente se, $[\hat{A}, \hat{B}] = 0$; caso contrário, forme $\frac{1}{2}(\hat{A}\hat{B} + \hat{B}\hat{A})$.

### Erro comum

Os estudantes frequentemente supõem que o produto $\hat{A}\hat{B}$ de dois operadores hermitianos é automaticamente hermitiano. Como $(\hat{A}\hat{B})^\dagger = \hat{B}^\dagger\hat{A}^\dagger = \hat{B}\hat{A}$, produtos que não comutam não são hermitianos e não podem representar observáveis físicos.

## Conceitos relacionados

Esta aula se apoia em espaço de Hilbert e notação bra-ket de Dirac e em Diagonalização de matrizes. Ela leva diretamente a Comutadores e incerteza generalizada, Teoria de perturbação não degenerada independente do tempo, Princípio variacional de Rayleigh-Ritz e Axiomas de Dirac-von Neumann do espaço de Hilbert da mecânica quântica.
