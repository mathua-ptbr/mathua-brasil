# Análise dimensional e escalonamento físico

Toda equação válida em física deve ser dimensionalmente consistente em ambos os lados: nunca se pode somar uma massa a um comprimento nem igualar uma energia a uma força. Além de detectar deslizes algébricos, a homogeneidade dimensional é um motor preditivo notavelmente poderoso. Igualando expoentes de massa, comprimento e tempo, é possível deduzir como o período de um pêndulo escala com a gravidade, como a força de arrasto escala com a velocidade do fluido ou como o período orbital escala com o raio orbital — muitas vezes a menos de uma única constante adimensional — antes mesmo de resolver uma única equação diferencial.

## Definição

Na mecânica clássica, toda grandeza física $Q$ carrega uma dimensão $[Q] = M^\alpha L^\beta T^\gamma$ expressa em três dimensões de base: massa $M$ (unidade SI $\text{kg}$), comprimento $L$ ($\text{m}$) e tempo $T$ ($\text{s}$). Dimensões derivadas importantes são velocidade $[v] = LT^{-1}$, aceleração $[a] = LT^{-2}$, força $[F] = MLT^{-2}$ ($\text{N}$), energia ou trabalho $[E] = ML^2T^{-2}$ ($\text{J}$), potência $[P] = ML^2T^{-3}$ ($\text{W}$) e momento angular $[L_{\text{ang}}] = ML^2T^{-1}$. Uma grandeza com $\alpha = \beta = \gamma = 0$ é adimensional (número puro).

## Homogeneidade dimensional e igualdade de expoentes

Para testar uma fórmula candidata ou deduzir uma lei de potência $Q = C\,A^p B^q D^r$ (em que $C$ é uma constante adimensional), substituem-se as dimensões de base $[A], [B], [D]$ e igualam-se os expoentes de $M$, $L$ e $T$ independentemente. Isso produz um sistema linear $3 \times 3$ para $(p, q, r)$. Além disso, os argumentos de funções transcendentes como $\sin(\cdot)$, $\exp(\cdot)$ e $\ln(\cdot)$ devem ser sempre estritamente adimensionais.

## Razões de escalonamento em lei de potência

Uma vez que a análise dimensional fixa os expoentes $Q \propto A^p B^q D^r$, o prefator adimensional desconhecido $C$ se cancela completamente em qualquer razão entre dois sistemas fisicamente semelhantes:
$$\frac{Q_2}{Q_1} = \left(\frac{A_2}{A_1}\right)^p \left(\frac{B_2}{B_1}\right)^q \left(\frac{D_2}{D_1}\right)^r.$$
Essa lei de escalonamento permite que engenheiros prevejam o comportamento em escala real a partir de modelos em túnel de vento e que astrônomos comparem planetas sem conhecer $C$.

## Grupos de Buckingham Pi na mecânica

Se um problema mecânico envolve $n$ variáveis físicas construídas a partir de $k$ dimensões de base independentes (tipicamente $k = 3$ para $M, L, T$), o teorema de Buckingham Pi afirma que a relação se reduz a $n - k$ grupos adimensionais independentes $\Pi_1, \dots, \Pi_{n-k}$. Por exemplo, um pêndulo com período $\tau$, comprimento $\ell$, massa $m$ e gravidade $g$ tem $n = 4$ variáveis e $k = 3$ dimensões de base, restando $n - k = 1$ grupo adimensional $\Pi_1 = \tau\sqrt{g/\ell}$, o que força $\tau = C\sqrt{\ell/g}$ independentemente de $m$.

## Dedução

Suponha que uma lei física relacione uma grandeza-alvo $Q$ a parâmetros $A_1, \dots, A_m$ com $[Q] = M^{q_M}L^{q_L}T^{q_T}$ e $[A_i] = M^{a_{Mi}}L^{a_{Li}}T^{a_{Ti}}$. Sob um reescalonamento das unidades de base $M \to \lambda_M M$, $L \to \lambda_L L$ e $T \to \lambda_T T$, a invariância física exige $Q(\lambda A) = \lambda_M^{q_M}\lambda_L^{q_L}\lambda_T^{q_T} Q(A)$. Para uma relação monomial $Q = C\prod_i A_i^{p_i}$, igualar as potências de $\lambda_M, \lambda_L, \lambda_T$ produz o sistema linear $\sum_i a_{Mi} p_i = q_M$, $\sum_i a_{Li} p_i = q_L$ e $\sum_i a_{Ti} p_i = q_T$. Quando a matriz de dimensões tem posto $k = 3$, a solução para três parâmetros de base independentes é única.

## Exemplo resolvido

Considere um pêndulo simples cujo período $\tau$ depende do comprimento do fio $\ell$, da massa do corpo $m$ e da aceleração da gravidade $g$: $\tau = C\,\ell^p m^q g^r$. Determine os expoentes $(p, q, r)$ e encontre o novo período se um pêndulo inicial de período $\tau_1 = 2\text{ s}$ tiver seu comprimento multiplicado por 9 no mesmo planeta.

Escrevem-se as dimensões de base: $[\tau] = T^1$, $[\ell] = L$, $[m] = M$ e $[g] = LT^{-2}$. Igualando as dimensões, obtém-se
$$M^0 L^0 T^1 = L^p M^q (LT^{-2})^r = M^q L^{p+r} T^{-2r}.$$
Igualam-se os expoentes: $q = 0$, $-2r = 1 \implies r = -1/2$ e $p + r = 0 \implies p = 1/2$. Assim, $\tau = C\sqrt{\ell/g}$. Escalando $\ell_2 = 9\ell_1$ com $g$ constante, obtém-se
$$\tau_2 = \tau_1 \sqrt{\frac{\ell_2}{\ell_1}} = (2\text{ s})\sqrt{9} = 6\text{ s}.$$
Verificação dimensional: $\sqrt{L/(LT^{-2})} = \sqrt{T^2} = T = \text{s}$.

## Casos-limite e validade

Quando um expoente é igual a zero ($q = 0$ acima), a análise dimensional prova que a variável não pode entrar na lei de potência, a menos que outra variável compartilhe sua dimensão de base. A análise dimensional não consegue determinar constantes puramente numéricas como $2\pi$ ou $1/2$, nem escolher entre duas combinações adimensionais concorrentes (como $v^2/(g\ell)$ e $\theta_0$ para um pêndulo de grande amplitude) sem equações físicas adicionais ou experimento.

### Erro comum

Estudantes às vezes tratam radianos como uma dimensão fundamental ao lado de $L$ e $T$, ou esquecem que fatores adimensionais como $1/2$ e $2\pi$ não podem ser recuperados apenas das dimensões. No SI, ângulos são razões entre comprimento de arco e raio ($L/L = 1$), de modo que a velocidade angular tem dimensão $T^{-1}$.

## Conceitos relacionados

Esta aula se apoia em Aceleração e cinemática de aceleração constante e em Resolução de sistemas com matrizes. Ela fundamenta Análise dimensional e teorema de Buckingham Pi, Hipótese do contínuo e número de Knudsen e Equação de estado dos gases ideais.
