# Álgebras de Clifford e representações de matrizes gama

Buscando uma equação de onda relativística de primeira ordem cujo quadrado reproduzisse o operador de Klein-Gordon $\partial_\mu\partial^\mu + m^2$, Dirac descobriu que coeficientes escalares falham porque $(\sum a^\mu \partial_\mu)^2$ gera termos cruzados indesejados $\partial_\mu\partial_\nu$. Eliminar esses termos cruzados exige coeficientes matriciais $\gamma^\mu$ que obedeçam à relação de anticomutação $\{\gamma^\mu, \gamma^\nu\} = 2\eta^{\mu\nu}I$ — a identidade que define uma **álgebra de Clifford**. As álgebras de Clifford unificam as matrizes de Pauli, os quaternions, as matrizes gama de Dirac e a geometria de espinores em dimensões superiores; sua dimensão matricial irredutível $2^{\lfloor d/2 \rfloor}$ determina o número exato de componentes espinoriais em qualquer dimensão $d$ do espaço-tempo.

## Álgebra de Clifford universal Cl(p, q) e dimensão 2^n

Dado um espaço vetorial real ou complexo $V$ de dimensão $n = p + q$ munido de uma forma bilinear simétrica $g$ de assinatura $(p, q)$, a álgebra de Clifford $\mathrm{Cl}(p, q)$ é o quociente da álgebra tensorial $T(V)$ pelo ideal bilateral gerado por $\{v \otimes v - g(v, v)\cdot 1 : v \in V\}$ (convenção da física: $\{\gamma^\mu, \gamma^\nu\} = 2\eta^{\mu\nu}I$; alguns textos de matemática usam $-g(v, v)$). Se $\{e_1, \dots, e_n\}$ é uma base ortogonal com $g(e_\mu, e_\nu) = \eta_{\mu\nu}$, então os monômios ordenados $e_{\mu_1} e_{\mu_2} \cdots e_{\mu_k}$ ($1 \le \mu_1 < \dots < \mu_k \le n$, $0 \le k \le n$) formam uma base do espaço vetorial $\mathrm{Cl}(p, q)$, dando dimensão total da álgebra $\dim \mathrm{Cl}(p, q) = \sum_{k=0}^n \binom{n}{k} = 2^n$.

## Álgebras de Clifford complexas e dimensão espinorial 2^(floor(d/2))

Sobre $\mathbb{C}$, todas as formas quadráticas não degeneradas da mesma dimensão $d$ são equivalentes, o que produz uma periodicidade simples:
- Para dimensão **par** $d = 2m$, $\mathbb{C}\mathrm{l}(d) \cong M_{2^m}(\mathbb{C})$ tem uma representação irredutível **única** (a menos de similaridade) de dimensão complexa $2^m = 2^{d/2}$ (espinores de Dirac). Para $d = 4$, $2^{4/2} = 4$, forçando matrizes gama $4 \times 4$!
- Para dimensão **ímpar** $d = 2m + 1$, $\mathbb{C}\mathrm{l}(d) \cong M_{2^m}(\mathbb{C}) \oplus M_{2^m}(\mathbb{C})$ tem **duas** representações irredutíveis inequivalentes de dimensão $2^m = 2^{(d-1)/2}$, distinguidas pelo sinal do produto de quiralidade $i^m \gamma^0\cdots\gamma^{d-1} = \pm I$.

## Traços, contrações e geradores de Lorentz das matrizes gama

Em $d = 4$ com $\eta = \operatorname{diag}(+1, -1, -1, -1)$ e matrizes gama $4 \times 4$, a relação de Clifford sozinha fixa todos os traços e contrações independentemente da representação (Dirac, Weyl ou Majorana): $\operatorname{Tr}(\gamma^{\mu_1}\cdots\gamma^{\mu_{2k+1}}) = 0$ para qualquer número ímpar de gamas, $\operatorname{Tr}(\gamma^\mu \gamma^\nu) = 4\eta^{\mu\nu}$, $\operatorname{Tr}(\gamma^\mu \gamma^\nu \gamma^\rho \gamma^\sigma) = 4(\eta^{\mu\nu}\eta^{\rho\sigma} - \eta^{\mu\rho}\eta^{\nu\sigma} + \eta^{\mu\sigma}\eta^{\nu\rho})$ e $\gamma_\mu \gamma^\mu = d\,I = 4I$. Além disso, os comutadores $S^{\mu\nu} = \frac{i}{4}[\gamma^\mu, \gamma^\nu]$ obedecem automaticamente à álgebra de Lie de Lorentz $\mathfrak{so}(1, 3)$, construindo a representação espinorial de Dirac $(1/2, 0) \oplus (0, 1/2)$!

## Definição

Seja $(V, g)$ um espaço vetorial de dimensão $d$ com forma bilinear simétrica não degenerada $g$ de assinatura $(p, q)$ ($p + q = d$). A **álgebra de Clifford** $\mathrm{Cl}(p, q)$ é a álgebra associativa com unidade gerada por $V$ sujeita à **relação de anticomutação de Clifford**
$$uv + vu = 2g(u, v)\,1 \qquad \text{para todos }u, v \in V.$$
Uma **representação de matrizes gama** é um homomorfismo de álgebras $\gamma \colon \mathrm{Cl}(p, q) \to \mathrm{End}(S)$ que envia uma base ortogonal a matrizes $\gamma^\mu$ satisfazendo $\{\gamma^\mu, \gamma^\nu\} = 2\eta^{\mu\nu}I$.

## Teorema

**Estrutura das álgebras de Clifford complexas e identidades de traço.** Seja $d = 2m$ par e seja $\{\gamma^\mu\}_{\mu=0}^{d-1}$ uma representação matricial complexa irredutível de $\mathbb{C}\mathrm{l}(d)$ de dimensão $N = 2^m$ que obedece a $\{\gamma^\mu, \gamma^\nu\} = 2\eta^{\mu\nu}I_N$. Então:
1. $\gamma^\mu \gamma_\mu = d\,I_N$;
2. $\operatorname{Tr}(\gamma^{\mu_1}\cdots\gamma^{\mu_{2k+1}}) = 0$ para todo produto ímpar;
3. $\operatorname{Tr}(\gamma^\mu \gamma^\nu) = N\eta^{\mu\nu}$ e $\operatorname{Tr}(\gamma^\mu\gamma^\nu\gamma^\rho\gamma^\sigma) = N(\eta^{\mu\nu}\eta^{\rho\sigma} - \eta^{\mu\rho}\eta^{\nu\sigma} + \eta^{\mu\sigma}\eta^{\nu\rho})$.

## Demonstração

Para (1), simetrizando a contração $\gamma^\mu \gamma_\mu = \frac{1}{2}\eta_{\mu\nu}\{\gamma^\mu, \gamma^\nu\} = \frac{1}{2}\eta_{\mu\nu}(2\eta^{\mu\nu}I_N) = \delta^\mu_\mu I_N = d\,I_N$.

Para (2), defina o operador de quiralidade $\gamma_* = i^{m - q}\gamma^0\gamma^1\cdots\gamma^{d-1}$ (escolhido com fase tal que $\gamma_*^2 = I_N$; em $d = 4$ com $(+, -, -, -)$, $\gamma_5 = i\gamma^0\gamma^1\gamma^2\gamma^3$ satisfaz $\gamma_5^2 = I_4$). Mover $\gamma^\mu$ além dos $d-1$ outros fatores distintos em $\gamma_*$ acarreta $d - 1 = 2m - 1$ (um número ímpar!) sinais negativos, de modo que $\gamma_* \gamma^\mu = -\gamma^\mu \gamma_*$ para todo $\mu$. Assim, para qualquer produto ímpar $P = \gamma^{\mu_1}\cdots\gamma^{\mu_{2k+1}}$, $\gamma_* P \gamma_* = (-1)^{2k+1} P = -P$. Pela ciclicidade do traço,
$$\operatorname{Tr}(P) = \operatorname{Tr}(\gamma_*^2 P) = \operatorname{Tr}(\gamma_* P \gamma_*) = -\operatorname{Tr}(P) \implies \operatorname{Tr}(P) = 0.$$

Para (3), a ciclicidade do traço dá $\operatorname{Tr}(\gamma^\mu \gamma^\nu) = \frac{1}{2}\operatorname{Tr}(\{\gamma^\mu, \gamma^\nu\}) = \eta^{\mu\nu}\operatorname{Tr}(I_N) = N\eta^{\mu\nu}$. Para quatro gamas, deslize $\gamma^\mu$ repetidamente para a direita usando $\gamma^\mu\gamma^\alpha = 2\eta^{\mu\alpha}I - \gamma^\alpha\gamma^\mu$:
$$\gamma^\mu\gamma^\nu\gamma^\rho\gamma^\sigma = 2\eta^{\mu\nu}\gamma^\rho\gamma^\sigma - 2\eta^{\mu\rho}\gamma^\nu\gamma^\sigma + 2\eta^{\mu\sigma}\gamma^\nu\gamma^\rho - \gamma^\nu\gamma^\rho\gamma^\sigma\gamma^\mu.$$
Tomando o traço e usando a ciclicidade $\operatorname{Tr}(\gamma^\nu\gamma^\rho\gamma^\sigma\gamma^\mu) = \operatorname{Tr}(\gamma^\mu\gamma^\nu\gamma^\rho\gamma^\sigma)$ obtém-se
$$2\operatorname{Tr}(\gamma^\mu\gamma^\nu\gamma^\rho\gamma^\sigma) = 2N\bigl(\eta^{\mu\nu}\eta^{\rho\sigma} - \eta^{\mu\rho}\eta^{\nu\sigma} + \eta^{\mu\sigma}\eta^{\nu\rho}\bigr),$$
e dividir por 2 completa a demonstração.

## Exemplo resolvido

Calcule a dimensão espinorial irredutível de Dirac e a dimensão total da álgebra de Clifford em $d = 6$ dimensões do espaço-tempo, e avalie $\operatorname{Tr}(\not{a}\not{b})$ em $d = 4$ para $a = (5, 2, -1, 0)$ e $b = (3, 1, 4, -2)$ usando a notação de Feynman $\not{a} = a_\mu \gamma^\mu$.
Em $d = 6 = 2(3)$, $\dim \mathrm{Cl}(1, 5) = 2^6 = 64$ e a representação espinorial de Dirac irredutível única tem dimensão $2^{6/2} = 8$ (coincidindo com $\dim M_8(\mathbb{C}) = 64$). Em $d = 4$ ($N = 4$),
$$a \cdot b = \eta_{\mu\nu}a^\mu b^\nu = 5(3) - 2(1) - (-1)(4) - 0(-2) = 15 - 2 + 4 = 17,$$
logo $\operatorname{Tr}(\not{a}\not{b}) = a_\mu b_\nu \operatorname{Tr}(\gamma^\mu\gamma^\nu) = 4(a\cdot b) = 4(17) = 68$.

## Contraexemplo

Em dimensões **ímpares** $d = 2m + 1$, a afirmação (2) do teorema falha: o traço de um produto ímpar de matrizes gama **não** precisa se anular! Tome $d = 3$ com métrica euclidiana $\delta_{ij}$ e as matrizes de Pauli $2 \times 2$ $\gamma^1 = \sigma_1$, $\gamma^2 = \sigma_2$, $\gamma^3 = \sigma_3$, que obedecem a $\{\sigma_i, \sigma_j\} = 2\delta_{ij}I_2$. Aqui o produto triplo é $\sigma_1\sigma_2\sigma_3 = i I_2$, de modo que $\operatorname{Tr}(\gamma^1\gamma^2\gamma^3) = 2i \neq 0$! Como $d - 1 = 2$ é par, o produto de quiralidade $\sigma_1\sigma_2\sigma_3$ comuta (em vez de anticomutar) com todo $\gamma^i$, quebrando o truque de inversão de sinal na demonstração.

### Erro comum

Os estudantes frequentemente confundem a dimensão da **álgebra de Clifford** $\dim \mathrm{Cl}(d) = 2^d$ com a dimensão de seu **espaço espinorial irredutível** $2^{\lfloor d/2 \rfloor}$. Em $d = 4$ dimensões do espaço-tempo, o espinor de Dirac tem $2^{4/2} = 4$ componentes, enquanto a própria álgebra de Clifford tem $2^4 = 16$ matrizes de base linearmente independentes (1 escalar, 4 vetores, 6 bivetores, 4 vetores axiais e 1 pseudoescalar).

## Conceitos relacionados

Esta aula se baseia na estrutura do grupo de Lorentz e na cobertura SL(2,C) e na multiplicação de matrizes. Ela fornece a base para a equação de Dirac, espinores e antipartículas.
