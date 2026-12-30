# Partículas idênticas, bósons, férmions e exclusão de Pauli

Objetos clássicos sempre podem ser pintados ou rastreados continuamente para distinguir a partícula 1 da partícula 2. Dois elétrons, dois fótons ou dois átomos de hélio-4 são fundamentalmente indistinguíveis: trocar os rótulos por meio de $\hat{P}_{12}$ deve deixar toda probabilidade observável inalterada, forçando as funções de onda de múltiplas partículas a serem totalmente simétricas (bósons, spin inteiro) ou totalmente antissimétricas (férmions, spin semi-inteiro). Esse único sinal de menos cria a exclusão de Pauli, a tabela periódica, as forças de troca covalentes, a pressão da anã branca e a condensação de Bose-Einstein.

## Simetria de troca e o teorema spin-estatística

Como $\hat{P}_{12}^2 = \hat{I}$, os autovalores de troca são estritamente $+1$ (bósons, spin inteiro) ou $-1$ (férmions, spin semi-inteiro). Um átomo ou núcleo composto é um bóson se contiver um número par de férmions e um férmion se contiver um número ímpar.

## Determinantes de Slater e princípio de exclusão de Pauli

Antissimetrizar $N$ férmions não interagentes em spin-orbitais $\phi_1, \dots, \phi_N$ fornece o determinante de Slater $\Psi = (N!)^{-1/2}\det[\phi_a(x_b)]$. Qualquer estado duplicado torna duas linhas idênticas, de modo que $\Psi \equiv 0$ (exclusão de Pauli). Para dois elétrons, orbitais espaciais simétricos se emparelham com o singleto de spin ($S = 0$), enquanto orbitais espaciais antissimétricos se emparelham com o tripleto de spin ($S = 1$).

## Contagem de estados de muitos corpos e interação de troca

Colocar $N$ partículas em $g$ estados de partícula única produz $g^N$ estados para partículas distinguíveis, $\binom{N + g - 1}{N}$ para bósons e $\binom{g}{N}$ para férmions. A simetria de troca também altera a separação quadrática média $\langle(x_1 - x_2)^2\rangle$, aproximando os bósons e afastando os férmions de tripleto espacialmente antissimétricos (reduzindo a repulsão coulombiana).

## Definição

Com $\hat{P}_{ij}^2 = \hat{I}$, $\hat{P}_{ij}\Psi = +\Psi$ (bósons) ou $-\Psi$ (férmions). Para $\psi_a, \psi_b$ ortonormais ($a \neq b$): $\Psi_\pm(1,2) = [\psi_a(1)\psi_b(2) \pm \psi_b(1)\psi_a(2)]/\sqrt{2}$. As contagens de microestados de muitos corpos para $N$ partículas em $g$ estados são
$$\Omega_{\text{dist}} = g^N, \qquad \Omega_{\text{boson}} = \binom{N + g - 1}{N}, \qquad \Omega_{\text{fermion}} = \binom{g}{N}.$$

## Dedução

Expandindo $\langle(x_1 - x_2)^2\rangle = \langle x_1^2\rangle + \langle x_2^2\rangle - 2\langle x_1 x_2\rangle$ em $\Psi_\pm$, obtém-se $\langle x_1 x_2\rangle_\pm = \langle x\rangle_a\langle x\rangle_b \pm |\langle a|x|b\rangle|^2$, logo $\langle(x_1 - x_2)^2\rangle_\pm = \langle(x_1 - x_2)^2\rangle_D \mp 2|\langle a|x|b\rangle|^2$. Estados espaciais simétricos se atraem estatisticamente, enquanto estados espaciais antissimétricos se repelem estatisticamente.

## Exemplo resolvido

Coloque $N = 3$ partículas idênticas não interagentes em um poço infinito unidimensional ($E_n = n^2 E_1$, $E_1 = 2.0\,\mathrm{eV}$); conte também os microestados para $N = 3, g = 5$.

1. Bósons: 3 em $n = 1 \implies 6.0\,\mathrm{eV}$. Férmions de spin 1/2 não polarizados: 2 em $n = 1$ mais 1 em $n = 2 \implies 12.0\,\mathrm{eV}$. Férmions com spin polarizado: $n = 1, 2, 3 \implies (1 + 4 + 9)(2.0) = 28.0\,\mathrm{eV}$.
2. Microestados ($N = 3, g = 5$): $\Omega_{\text{boson}} = \binom{7}{3} = 35$ e $\Omega_{\text{fermion}} = \binom{5}{3} = 10$.

## Casos limites e validade

Quando duas partículas idênticas têm sobreposição espacial nula ($\langle a|x|b\rangle = 0$), os termos de troca se anulam e elas se comportam efetivamente como distinguíveis. Para $g \gg N$ (gás diluído a alta temperatura), tanto $\binom{N+g-1}{N}$ quanto $\binom{g}{N}$ tendem a $g^N/N!$ (limite de Maxwell-Boltzmann). Em sistemas estritamente bidimensionais, fases de troca fracionárias permitem anyons.

### Erro comum

Os estudantes frequentemente afirmam que dois elétrons nunca podem ocupar o mesmo orbital espacial. Como o $\Psi = \Psi_{\text{space}}\chi_{\text{spin}}$ total deve ser antissimétrico, dois elétrons PODEM compartilhar exatamente o mesmo orbital espacial (como no hélio $1s^2$) sempre que seus spins formarem o singleto antissimétrico $S = 0$.

## Conceitos relacionados

Esta aula se baseia em Adição de momento angular e série de Clebsch-Gordan e em Bósons e férmions indistinguíveis em ensembles grande canônicos.
