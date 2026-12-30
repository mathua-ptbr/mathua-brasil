# Princípio min-max de Courant-Fischer para autovalores

A diagonalização exata de um operador de Schrödinger $H = -\Delta + V$ só é possível para um punhado de potenciais solúveis. Para todos os outros sistemas quânticos — átomos de hélio, moléculas, pontos quânticos — o princípio min-max de Courant-Fischer transforma a estimativa de autovalores em um problema variacional exato sobre subespaços de dimensão finita do domínio do operador. Além de fornecer cotas superiores rigorosas para as energias do estado fundamental por meio de funções de onda de teste, a caracterização min-max controla as energias dos estados excitados, prova a monotonicidade dos autovalores quando potenciais ou domínios mudam e estabelece quantos estados ligados um poço de potencial suporta.

## Quocientes de Rayleigh e a cota variacional do estado fundamental

Para um operador autoadjunto $H$ limitado inferiormente em $\mathcal{H}$, o **quociente de Rayleigh** de um vetor não nulo $\psi \in \mathcal{D}(H)$ (ou, mais geralmente, no domínio da forma $\mathcal{Q}(H)$) é $R_H(\psi) = \frac{\langle \psi, H\psi \rangle}{\|\psi\|^2}$. Pelo teorema espectral, o ínfimo do espectro satisfaz $E_0 = \inf \sigma(H) = \inf_{0 \neq \psi \in \mathcal{D}(H)} R_H(\psi)$. Consequentemente, todo estado de teste normalizado $\psi$ fornece uma cota superior estrita $\langle \psi, H\psi \rangle \ge E_0$, com igualdade se e somente se $\psi$ é uma autofunção do estado fundamental.

## Caracterização min-max dos estados excitados

Para acessar o $n$-ésimo autovalor $\mu_n(H)$ abaixo do limiar do espectro essencial $\Sigma = \inf \sigma_{\mathrm{ess}}(H)$ sem já conhecer os primeiros $n-1$ autovetores exatos, Courant e Fischer minimizam o pior caso do quociente de Rayleigh sobre todos os subespaços $n$-dimensionais $W \subset \mathcal{D}(H)$:
$$\mu_n(H) = \inf_{\substack{W \subset \mathcal{D}(H) \\ \dim W = n}} \;\sup_{\substack{\psi \in W \\ \|\psi\| = 1}} \langle \psi, H\psi \rangle = \sup_{\phi_1, \dots, \phi_{n-1} \in \mathcal{H}} \;\inf_{\substack{\psi \in \mathcal{D}(H),\, \|\psi\| = 1 \\ \psi \perp \phi_1, \dots, \phi_{n-1}}} \langle \psi, H\psi \rangle.$$
Se $\mu_n(H) < \Sigma$, então $\mu_n(H)$ é o $n$-ésimo autovalor discreto contado com multiplicidade; se $\mu_n(H) = \Sigma$, então $H$ tem menos de $n$ autovalores estritamente abaixo de $\Sigma$.

## Monotonicidade de domínio e comparação de autovalores

O min-max implica imediatamente duas leis de comparação poderosas. Primeiro, se $H_1 \le H_2$ no sentido da forma quadrática ($\langle \psi, H_1\psi \rangle \le \langle \psi, H_2\psi \rangle$ em um domínio comum), então $\mu_n(H_1) \le \mu_n(H_2)$ para todo $n \ge 1$. Segundo, para laplacianos de Dirichlet em domínios abertos encaixados $\Omega_1 \subset \Omega_2$, estender as funções por zero embute $H_0^1(\Omega_1) \subset H_0^1(\Omega_2)$, ampliando o conjunto de subespaços $n$-dimensionais $W$ e forçando $\lambda_n^{\mathrm{Dir}}(\Omega_2) \le \lambda_n^{\mathrm{Dir}}(\Omega_1)$: encolher uma caixa empurra todos os níveis de energia para cima.

## Definição

Seja $H$ um operador autoadjunto semilimitado em um espaço de Hilbert de dimensão infinita $\mathcal{H}$ com domínio da forma $\mathcal{Q}(H)$ e ínfimo do espectro essencial $\Sigma = \inf \sigma_{\mathrm{ess}}(H)$ (tomando $\Sigma = +\infty$ se $\sigma_{\mathrm{ess}}(H) = \emptyset$). Para cada inteiro $n \ge 1$, o **$n$-ésimo valor min-max** é
$$\mu_n(H) = \inf_{\substack{W \subset \mathcal{D}(H) \\ \dim W = n}} \;\sup_{\substack{\psi \in W \\ \|\psi\| = 1}} \langle \psi, H\psi \rangle.$$

## Teorema

**Teorema min-max de Courant-Fischer (Reed-Simon).** Para todo $n \ge 1$, ou:
1. $H$ tem pelo menos $n$ autovalores (contados com multiplicidade) abaixo de $\Sigma$, caso em que $\mu_n(H) = \lambda_n(H)$ é o $n$-ésimo menor autovalor; ou
2. $H$ tem menos de $n$ autovalores abaixo de $\Sigma$, caso em que $\mu_n(H) = \Sigma$ e $\mu_k(H) = \Sigma$ para todo $k \ge n$.

## Demonstração

Provamos o caso discreto de multiplicidade finita em que $\lambda_1 \le \lambda_2 \le \dots \le \lambda_n < \Sigma$ com autovetores ortonormais $e_1, \dots, e_n$ (o caso geral decompõe $\mathcal{H}$ por meio da projeção espectral $E_H((-\infty, \Sigma))$).

*Cota superior ($\mu_n \le \lambda_n$)*: Escolha o subespaço $n$-dimensional $W_0 = \operatorname{span}\{e_1, \dots, e_n\} \subset \mathcal{D}(H)$. Qualquer vetor unitário $\psi = \sum_{k=1}^n c_k e_k \in W_0$ satisfaz $\sum_{k=1}^n |c_k|^2 = 1$ e
$$\langle \psi, H\psi \rangle = \sum_{k=1}^{n} \lambda_k |c_k|^2 \le \lambda_n \sum_{k=1}^{n} |c_k|^2 = \lambda_n.$$
Portanto $\sup_{\psi \in W_0, \|\psi\|=1} \langle \psi, H\psi \rangle \le \lambda_n$, o que dá $\mu_n(H) \le \lambda_n$.

*Cota inferior ($\mu_n \ge \lambda_n$)*: Seja $W \subset \mathcal{D}(H)$ um subespaço $n$-dimensional qualquer, e considere o subespaço $(n-1)$-dimensional $V_{n-1} = \operatorname{span}\{e_1, \dots, e_{n-1}\}$. A projeção linear $P_{n-1} \colon W \to V_{n-1}$ leva um espaço $n$-dimensional em um espaço $(n-1)$-dimensional, então pelo teorema do núcleo e da imagem $\ker(P_{n-1}) = W \cap V_{n-1}^{\perp}$ tem dimensão pelo menos 1. Escolha um vetor unitário $\psi \in W \cap V_{n-1}^{\perp}$. Como $E_H((-\infty, \lambda_n)) \psi = 0$ em $V_{n-1}^{\perp}$ (todo o espectro em $V_{n-1}^{\perp}$ está em $[\lambda_n, \infty)$), o teorema espectral fornece
$$\langle \psi, H\psi \rangle = \int_{[\lambda_n, \infty)} \lambda\,d\langle \psi, E_H(\lambda)\psi \rangle \ge \lambda_n \int_{[\lambda_n, \infty)} d\langle \psi, E_H(\lambda)\psi \rangle = \lambda_n.$$
Portanto $\sup_{\psi \in W, \|\psi\|=1} \langle \psi, H\psi \rangle \ge \lambda_n$ para todo $W$ $n$-dimensional, provando $\mu_n(H) \ge \lambda_n$. Combinando as duas desigualdades, obtém-se $\mu_n(H) = \lambda_n$.

## Exemplo resolvido

Considere a hamiltoniana matricial simétrica $3 \times 3$
$$H = \begin{pmatrix} 5 & 2 & 0 \\ 2 & 5 & 0 \\ 0 & 0 & 9 \end{pmatrix},$$
cujos autovalores exatos são $\lambda_1 = 3$, $\lambda_2 = 7$ e $\lambda_3 = 9$. Teste um vetor de teste normalizado $\psi = (3/5, -4/5, 0)^{T}$ para $\lambda_1$:
$$H\psi = \begin{pmatrix} 15/5 - 8/5 \\ 6/5 - 20/5 \\ 0 \end{pmatrix} = \begin{pmatrix} 7/5 \\ -14/5 \\ 0 \end{pmatrix}, \qquad R_H(\psi) = \frac{21 + 56}{25} = \frac{77}{25} = 3{,}08 \ge 3 = \lambda_1.$$
Para $\lambda_2$, restrinja $H$ ao subespaço de teste 2D $W = \operatorname{span}\{(1, 0, 0)^T, (0, 0, 1)^T\}$: a matriz restrita é $\operatorname{diag}(5, 9)$ com maior autovalor $9 \ge 7 = \lambda_2$, confirmando a cota superior de Courant-Fischer.

## Contraexemplo

O teorema exige que $H$ seja **limitado inferiormente**. Para o operador de Dirac livre $H_D = -i\boldsymbol{\alpha}\cdot\nabla + m\beta$ em $L^2(\mathbb{R}^3; \mathbb{C}^4)$, o espectro é $(-\infty, -m] \cup [m, +\infty)$, ilimitado tanto superior quanto inferiormente. Tomando qualquer subespaço $n$-dimensional $W$ dentro do subespaço espectral de energia negativa, obtém-se $\sup_{\psi \in W, \|\psi\|=1} \langle \psi, H_D\psi \rangle$ arbitrariamente negativo, de modo que $\mu_n(H_D) = -\infty$ para todo $n$ (colapso variacional) e a minimização ingênua de Rayleigh-Ritz falha em localizar estados ligados de energia positiva.

### Erro comum

Os estudantes frequentemente aplicam a cota variacional do estado fundamental a um estado excitado $\lambda_2$ usando um estado de teste $\psi$ que é ortogonal apenas a um estado fundamental *aproximado* $\tilde{e}_1$ em vez do estado fundamental exato $e_1$. Como $\psi$ pode reter uma pequena componente ao longo de $e_1$, $R_H(\psi)$ pode cair *abaixo* de $\lambda_2$; para garantir uma cota superior para $\lambda_2$, é preciso diagonalizar $H$ em um subespaço de teste bidimensional completo $W$ e tomar seu maior autovalor (entrelaçamento de Hylleraas-Undheim-MacDonald).

## Conceitos relacionados

Esta aula se baseia em Espectro discreto e essencial de operadores de Schrödinger e Princípio variacional de Rayleigh-Ritz. Ela fundamenta a química quântica variacional e as cotas de geometria espectral.
