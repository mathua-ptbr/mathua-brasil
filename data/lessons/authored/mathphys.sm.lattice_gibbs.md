# Modelos de spin em reticulado e medidas de Gibbs em volume finito

A mecânica estatística rigorosa estuda como o comportamento termodinâmico macroscópico — magnetização, energia livre, transições de fase abruptas — emerge de interações microscópicas locais entre um número enorme de graus de liberdade discretos. Em um modelo de spin em reticulado, cada sítio de uma caixa finita $\Lambda \Subset \mathbb{Z}^d$ carrega um spin $\sigma_x \in S$ (como $\{-1, +1\}$ para Ising ou $\{1, \dots, q\}$ para Potts), interagindo com seus vizinhos e com uma configuração de fronteira fixa $\eta$ fora de $\Lambda$. A medida de Gibbs em volume finito pondera cada configuração pelo seu fator de Boltzmann $e^{-\beta H_\Lambda^\eta(\sigma)}$ e satisfaz um princípio variacional estrito: é a única distribuição de probabilidade que minimiza o funcional de energia livre de Helmholtz.

## Espaços de configuração, hamiltonianas e condições de contorno

Seja $\Lambda \Subset \mathbb{Z}^d$ um subconjunto finito do reticulado hipercúbico $d$-dimensional e seja $\Omega_\Lambda = \{-1, +1\}^\Lambda$ o espaço de configuração finito de tamanho $|\Omega_\Lambda| = 2^{|\Lambda|}$. Para uma configuração de fronteira externa fixa $\eta \in \Omega = \{-1, +1\}^{\mathbb{Z}^d}$, a **hamiltoniana de Ising** de vizinhos mais próximos com acoplamento $J \in \mathbb{R}$ ($J > 0$ ferromagnético, $J < 0$ antiferromagnético) e campo magnético $h \in \mathbb{R}$ é
$$H_\Lambda^{\eta}(\sigma) = -J \sum_{\substack{\{x, y\} \subset \Lambda \\ \|x-y\|_1 = 1}} \sigma_x \sigma_y - J \sum_{\substack{x \in \Lambda,\, y \in \Lambda^c \\ \|x-y\|_1 = 1}} \sigma_x \eta_y - h \sum_{x \in \Lambda} \sigma_x.$$
Escolhas comuns de fronteira incluem livre (descartando a segunda soma), tudo-mais ($\eta \equiv +1$), tudo-menos ($\eta \equiv -1$) e periódica (identificando faces opostas de uma caixa em um toro).

## Distribuições de Gibbs em volume finito e funções de partição

Na temperatura inversa $\beta = 1/(k_B T) > 0$, a **especificação de Gibbs em volume finito** é a medida de probabilidade em $\Omega_\Lambda$ dada por
$$\mu_\Lambda^{\eta}(\sigma) = \frac{1}{Z_\Lambda^{\eta}(\beta, h)}\exp\!\bigl(-\beta H_\Lambda^{\eta}(\sigma)\bigr), \qquad Z_\Lambda^{\eta}(\beta, h) = \sum_{\sigma \in \Omega_\Lambda} \exp\!\bigl(-\beta H_\Lambda^{\eta}(\sigma)\bigr).$$
Como $Z_\Lambda^\eta$ é uma soma finita de exponenciais analíticas estritamente positivas, toda esperança em volume finito $\langle f \rangle_\Lambda^\eta = \sum_\sigma f(\sigma)\mu_\Lambda^\eta(\sigma)$ é real-analítica em $(\beta, h)$ — o que significa que transições de fase genuinamente não analíticas NUNCA podem ocorrer em volume finito! Derivadas de $\ln Z_\Lambda^\eta$ geram diretamente cumulantes: $\frac{\partial \ln Z}{\partial (\beta h)} = \langle M_\Lambda \rangle$ (magnetização) e $\frac{\partial^2 \ln Z}{\partial (\beta h)^2} = \operatorname{Var}(M_\Lambda) \ge 0$ (suscetibilidade).

## Princípio variacional de Gibbs e entropia relativa

Para qualquer distribuição de probabilidade $\nu$ em $\Omega_\Lambda$, defina seu **funcional de energia livre** $\mathcal{F}_\Lambda(\nu) = \mathbb{E}_\nu[H_\Lambda^\eta] - \beta^{-1} S(\nu)$, onde $S(\nu) = -\sum_\sigma \nu(\sigma)\ln\nu(\sigma)$ é a entropia de Shannon (em unidades $k_B = 1$). A medida de Gibbs $\mu_\Lambda^\eta$ minimiza $\mathcal{F}_\Lambda(\nu)$ de forma única, atingindo o valor mínimo $-\beta^{-1}\ln Z_\Lambda^\eta$.

## Definição

Seja $\Lambda \Subset \mathbb{Z}^d$ finito, $\Omega_\Lambda = S^\Lambda$ um espaço de configuração de spin finito, $H_\Lambda^\eta \colon \Omega_\Lambda \to \mathbb{R}$ uma hamiltoniana com condição de contorno $\eta$ e $\beta > 0$. A **medida de Gibbs em volume finito** é
$$\mu_\Lambda^{\eta}(\sigma) = \frac{e^{-\beta H_\Lambda^{\eta}(\sigma)}}{Z_\Lambda^{\eta}}, \qquad Z_\Lambda^{\eta} = \sum_{\omega \in \Omega_\Lambda} e^{-\beta H_\Lambda^{\eta}(\omega)}.$$
A **divergência de Kullback-Leibler** (entropia relativa) de $\nu$ em relação a $\mu$ é $D_{\mathrm{KL}}(\nu \| \mu) = \sum_{\sigma} \nu(\sigma)\ln\frac{\nu(\sigma)}{\mu(\sigma)}$.

## Teorema

**Princípio variacional de Gibbs em volume finito.** Para toda medida de probabilidade $\nu$ em $\Omega_\Lambda$,
$$\mathcal{F}_\Lambda(\nu) \equiv \sum_{\sigma \in \Omega_\Lambda} \nu(\sigma) H_\Lambda^{\eta}(\sigma) + \frac{1}{\beta}\sum_{\sigma \in \Omega_\Lambda} \nu(\sigma)\ln\nu(\sigma) \ge -\frac{1}{\beta}\ln Z_\Lambda^{\eta},$$
com igualdade se e somente se $\nu = \mu_\Lambda^{\eta}$.

## Demonstração

Como $\mu_\Lambda^{\eta}(\sigma) = Z_\Lambda^{-1}e^{-\beta H_\Lambda^{\eta}(\sigma)} > 0$ para todo $\sigma \in \Omega_\Lambda$, reescreva $\beta H_\Lambda^{\eta}(\sigma) = -\ln\mu_\Lambda^{\eta}(\sigma) - \ln Z_\Lambda^{\eta}$. Substitua essa identidade em $\beta\mathcal{F}_\Lambda(\nu)$:
$$\beta\mathcal{F}_\Lambda(\nu) = \sum_{\sigma \in \Omega_\Lambda} \nu(\sigma)\bigl(-\ln\mu_\Lambda^{\eta}(\sigma) - \ln Z_\Lambda^{\eta} + \ln\nu(\sigma)\bigr) = -\ln Z_\Lambda^{\eta} + \sum_{\sigma \in \Omega_\Lambda} \nu(\sigma)\ln\frac{\nu(\sigma)}{\mu_\Lambda^{\eta}(\sigma)},$$
onde $0\ln 0 = 0$. Usando a desigualdade estrita elementar $\ln x \le x - 1$ para $x > 0$ (com igualdade se e somente se $x = 1$) aplicada a $x = \mu_\Lambda^{\eta}(\sigma)/\nu(\sigma)$ no suporte $A = \{\sigma : \nu(\sigma) > 0\}$, obtemos
$$-D_{\mathrm{KL}}(\nu \| \mu_\Lambda^{\eta}) = \sum_{\sigma \in A} \nu(\sigma)\ln\frac{\mu_\Lambda^{\eta}(\sigma)}{\nu(\sigma)} \le \sum_{\sigma \in A} \nu(\sigma)\left(\frac{\mu_\Lambda^{\eta}(\sigma)}{\nu(\sigma)} - 1\right) = \sum_{\sigma \in A}\mu_\Lambda^{\eta}(\sigma) - 1 \le 1 - 1 = 0.$$
Portanto $D_{\mathrm{KL}}(\nu \| \mu_\Lambda^\eta) \ge 0$, o que dá $\mathcal{F}_\Lambda(\nu) \ge -\beta^{-1}\ln Z_\Lambda^\eta$. A igualdade exige tanto $\mu_\Lambda^\eta(\sigma)/\nu(\sigma) = 1$ em $A$ quanto $\sum_{\sigma \in A}\mu_\Lambda^\eta(\sigma) = 1$, forçando $\nu(\sigma) = \mu_\Lambda^\eta(\sigma)$ para todo $\sigma \in \Omega_\Lambda$.

## Exemplo resolvido

Considere um sistema de Ising ferromagnético de dois spins ($\Lambda = \{1, 2\}$) com condições de contorno livres, $J = 2$, $h = 0$ e $\beta = 0.5$. As quatro configurações $(\sigma_1, \sigma_2) \in \{-1, +1\}^2$ têm energias $H(+,+) = H(-,-) = -2$ e $H(+,-) = H(-,+) = +2$. Em $\beta = 0.5$, $\beta J = 1$, então os pesos de Boltzmann são $e^{+1}$ para cada par alinhado e $e^{-1}$ para cada par antialinhado. A função de partição é
$$Z = 2e^{1} + 2e^{-1} = 4\cosh(1) \approx 6.1723.$$
As probabilidades de Gibbs são $\mu(+,+) = \mu(-,-) = \frac{e}{4\cosh 1} \approx 0.4404$ e $\mu(+,-) = \mu(-,+) = \frac{e^{-1}}{4\cosh 1} \approx 0.0596$. A correlação spin-spin é $\langle \sigma_1 \sigma_2 \rangle = \frac{2e^1 - 2e^{-1}}{2e^1 + 2e^{-1}} = \tanh(1) \approx 0.7616$.

## Contraexemplo

Se a interação não for somável ou se abandonarmos a normalização em volume finito (permitindo $Z = \infty$), a medida de Gibbs deixa de existir como distribuição de probabilidade. Mesmo em um **único sítio** com um spin contínuo ilimitado $\phi \in \mathbb{R}$ e potencial invertido $H(\phi) = -\phi^2$ para qualquer $\beta > 0$, $\int_{\mathbb{R}} e^{+\beta\phi^2}\,d\phi = +\infty$, de modo que nenhuma medida de Gibbs existe e $\mathcal{F}(\nu)$ é ilimitado inferiormente ($\inf_\nu \mathcal{F}(\nu) = -\infty$). Analogamente, para um sistema finito com $h = 0$, $\langle \sigma_x \rangle_\Lambda^{\mathrm{free}} = 0$ identicamente por simetria de inversão de spin $\sigma \mapsto -\sigma$, demonstrando por que a magnetização espontânea não pode aparecer em volume finito sem condições de contorno que quebrem a simetria e o limite de volume infinito.

### Erro comum

Estudantes frequentemente calculam a energia de um reticulado de Ising finito somando $\sum_{x \in \Lambda} \sum_{y \sim x} (-J\sigma_x\sigma_y)$ sem um fator de $1/2$, contando cada ligação interior duas vezes enquanto contam as ligações de fronteira apenas uma vez. Sempre indexe as somas sobre **arestas não ordenadas** $\{x, y\}$ (ou inclua $\frac{1}{2}$ estritamente nos pares interiores $(x, y) \in \Lambda \times \Lambda$ e NÃO nos pares de fronteira $(x, y) \in \Lambda \times \Lambda^c$).

## Conceitos relacionados

Esta aula se baseia no modelo de Ising e transições de fase de campo médio e em Probabilidade condicional de um evento. Ela fornece a base para Estados de Gibbs em volume infinito e equações DLR, Existência do limite termodinâmico para a energia livre, Solução por matriz de transferência do modelo de Ising unidimensional e Desigualdades de correlação: Griffiths e FKG.
