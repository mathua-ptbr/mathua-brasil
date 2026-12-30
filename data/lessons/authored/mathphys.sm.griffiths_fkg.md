# Desigualdades de correlação: Griffiths e FKG

Soluções exatas de modelos de spin em reticulados existem apenas em casos especiais, como cadeias unidimensionais e o modelo de Ising bidimensional com campo nulo; em três dimensões ou com campo magnético não nulo, nenhuma função de partição em forma fechada é conhecida. As desigualdades de correlação contornam a solubilidade exata estabelecendo leis de monotonicidade rigorosas diretamente a partir do **sinal** dos acoplamentos ferromagnéticos $J_{xy} \ge 0$. As desigualdades de Griffiths (GKS) provam que produtos de spins têm esperanças não negativas e que aumentar qualquer acoplamento ferromagnético ou campo magnético só pode aumentar toda correlação de spins, enquanto a desigualdade de Fortuin-Kasteleyn-Ginibre (FKG) generaliza a associação positiva para observáveis crescentes arbitrários em reticulados distributivos!

## Primeira e segunda desigualdades de Griffiths (GKS)

Considere um hamiltoniano de Ising ferromagnético geral em um conjunto finito $\Lambda$: $H(\sigma) = -\sum_{A \subset \Lambda} J_A \sigma_A$, onde $\sigma_A = \prod_{x \in A} \sigma_x$ e **todo** acoplamento satisfaz $J_A \ge 0$ (incluindo acoplamentos de pares $J_{\{x,y\}} \ge 0$ e campos positivos $J_{\{x\}} = h_x \ge 0$). Griffiths (1967), estendido por Kelly e Sherman (GKS), provou duas desigualdades fundamentais para todos os subconjuntos $A, B \subset \Lambda$:
1. **GKS-I**: $\langle \sigma_A \rangle \ge 0$;
2. **GKS-II**: $\langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle \ge 0$.

Como $\frac{\partial \langle \sigma_A \rangle}{\partial (\beta J_B)} = \langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle$, a GKS-II diz imediatamente que **toda correlação de spins $\langle \sigma_A \rangle$ é uma função não decrescente de todo acoplamento ferromagnético $J_B$**! Consequentemente, a temperatura inversa crítica $\beta_c(d)$ decresce monotonicamente com a dimensão $d$ ($\beta_c(\mathbb{Z}^3) \le \beta_c(\mathbb{Z}^2)$); o limite termodinâmico $\lim_{\Lambda \uparrow \mathbb{Z}^d} \langle \sigma_A \rangle_\Lambda^{\mathrm{free}}$ existe monotonicamente!

## Condição de reticulado de FKG e associação positiva

Enquanto a GKS se aplica a monômios $\sigma_A$ com $h \ge 0$, a **desigualdade de FKG** vale para *todos* os pares de funções **crescentes** coordenada a coordenada $f, g \colon \{-1, +1\}^\Lambda \to \mathbb{R}$ ($f(\sigma) \le f(\sigma')$ sempre que $\sigma_x \le \sigma'_x$ para todo $x$), para campos magnéticos reais **arbitrários** $h_x \in \mathbb{R}$ (mesmo negativos ou variando espacialmente!). Uma medida de probabilidade estritamente positiva $\mu$ em $\Omega_\Lambda$ satisfaz a **condição de reticulado de FKG** se, para todos $\sigma, \tau \in \Omega_\Lambda$,
$$\mu(\sigma \vee \tau)\,\mu(\sigma \wedge \tau) \ge \mu(\sigma)\,\mu(\tau),$$
onde $(\sigma \vee \tau)_x = \max(\sigma_x, \tau_x)$ e $(\sigma \wedge \tau)_x = \min(\sigma_x, \tau_x)$. Sempre que $\mu$ satisfaz a condição de reticulado de FKG, todo par de observáveis crescentes é positivamente correlacionado: $\langle fg \rangle_\mu \ge \langle f \rangle_\mu \langle g \rangle_\mu$.

## Dominância estocástica e monotonicidade nas condições de contorno

Uma consequência direta da FKG é a **ordenação estocástica** das condições de contorno: para modelos de Ising ferromagnéticos ($J_{xy} \ge 0$), $\eta \le \eta'$ implica $\langle f \rangle_\Lambda^\eta \le \langle f \rangle_\Lambda^{\eta'}$ para todo observável crescente $f$. Em particular, o estado de Gibbs tudo-mais $\mu^+$ e o estado tudo-menos $\mu^-$ limitam **todo** estado de Gibbs DLR de volume infinito $\mu \in \mathcal{G}(\gamma)$: $\langle f \rangle_{\mu^-} \le \langle f \rangle_\mu \le \langle f \rangle_{\mu^+}$! Portanto $\mathcal{G}(\gamma)$ é um singleton (sem transição de fase) se e somente se $\langle \sigma_0 \rangle_{\mu^+} = \langle \sigma_0 \rangle_{\mu^-}$!

## Definição

Equipe $\Omega_\Lambda = \{-1, +1\}^\Lambda$ com a ordem parcial componente a componente $\sigma \le \tau \iff \sigma_x \le \tau_x$ para todo $x \in \Lambda$, junção $(\sigma \vee \tau)_x = \max(\sigma_x, \tau_x)$ e interseção $(\sigma \wedge \tau)_x = \min(\sigma_x, \tau_x)$. Uma função $f \colon \Omega_\Lambda \to \mathbb{R}$ é **crescente** se $\sigma \le \tau \implies f(\sigma) \le f(\tau)$. Uma medida de probabilidade estritamente positiva $\mu$ em $\Omega_\Lambda$ satisfaz a **condição de reticulado de FKG** (log-supermodularidade) se $\mu(\sigma \vee \tau)\mu(\sigma \wedge \tau) \ge \mu(\sigma)\mu(\tau)$ para todos $\sigma, \tau \in \Omega_\Lambda$.

## Teorema

**Teoremas de Griffiths-Kelly-Sherman (GKS) e FKG.**
1. (**GKS**) Para qualquer sistema de spins ferromagnético finito $H(\sigma) = -\sum_{B \subset \Lambda} J_B \sigma_B$ com $J_B \ge 0$ para todo $B$ e $\beta \ge 0$, todo par $A, B \subset \Lambda$ satisfaz $\langle \sigma_A \rangle \ge 0$ e $\langle \sigma_A \sigma_B \rangle \ge \langle \sigma_A \rangle\langle \sigma_B \rangle$.
2. (**FKG**) Se $\mu$ satisfaz a condição de reticulado de FKG em $\Omega_\Lambda$ (o que vale para toda medida de Ising ferromagnética de vizinhos mais próximos com $J_{xy} \ge 0$ e $h_x \in \mathbb{R}$ arbitrário), então $\langle fg \rangle_\mu \ge \langle f \rangle_\mu \langle g \rangle_\mu$ para todas as funções crescentes $f, g \colon \Omega_\Lambda \to \mathbb{R}$.

## Demonstração

Provamos GKS-I e GKS-II via a expansão de variáveis duplicadas de Ginibre (completamente elementar e exata!).

Para **GKS-I**, expanda $e^{-\beta H(\sigma)} = \prod_B \sum_{n_B = 0}^{\infty} \frac{(\beta J_B)^{n_B}}{n_B!}(\sigma_B)^{n_B}$ em uma soma de coeficientes não negativos vezes produtos $\sigma_C$. Como $\sum_{\sigma \in \{\pm 1\}^\Lambda} \sigma_C = 2^{|\Lambda|}$ se $C = \emptyset$ e 0 caso contrário, todo termo em $Z\langle \sigma_A \rangle = \sum_\sigma \sigma_A e^{-\beta H(\sigma)}$ é não negativo! Dividindo por $Z > 0$ obtemos $\langle \sigma_A \rangle \ge 0$.

Para **GKS-II**, introduza uma cópia independente $\tau \in \{\pm 1\}^\Lambda$ dos spins e simetrize sobre $\sigma \leftrightarrow \tau$:
$$Z^2\bigl(\langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle\bigr) = \frac{1}{2}\sum_{\sigma, \tau} (\sigma_A - \tau_A)(\sigma_B - \tau_B)\exp\!\left(\sum_C \beta J_C(\sigma_C + \tau_C)\right).$$
Mude as variáveis para $\tau_x$ e $\rho_x = \sigma_x\tau_x \in \{-1, +1\}$, de modo que $\sigma_C = \rho_C\tau_C$, $(\sigma_A - \tau_A)(\sigma_B - \tau_B) = (\rho_A - 1)(\rho_B - 1)\tau_{A \triangle B}$ e $\sigma_C + \tau_C = (\rho_C + 1)\tau_C$. Expandindo a exponencial em potências de $\beta J_C \ge 0$, todo fator $(\rho_A - 1)(\rho_B - 1) \ge 0$ (ambos os fatores são não positivos), todo $(\rho_C + 1) \ge 0$ e todo $\sum_\tau \tau_D \in \{0, 2^{|\Lambda|}\}$ é não negativo! Logo, cada parcela individual é não negativa, provando $\langle \sigma_A \sigma_B \rangle - \langle \sigma_A \rangle\langle \sigma_B \rangle \ge 0$.

Para **FKG**, verifique a condição de reticulado para o Ising ferromagnético $H(\sigma) = -\sum_{\{x,y\}} J_{xy}\sigma_x\sigma_y - \sum_x h_x \sigma_x$: $\ln\mu(\sigma\vee\tau) + \ln\mu(\sigma\wedge\tau) - \ln\mu(\sigma) - \ln\mu(\tau) = \beta\sum_{\{x,y\}} J_{xy}\bigl((\sigma_x\vee\tau_x)(\sigma_y\vee\tau_y) + (\sigma_x\wedge\tau_x)(\sigma_y\wedge\tau_y) - \sigma_x\sigma_y - \tau_x\tau_y\bigr)$. Os termos de campo se cancelam identicamente, pois $(\sigma_x \vee \tau_x) + (\sigma_x \wedge \tau_x) = \sigma_x + \tau_x$, enquanto em cada aresta o colchete é igual a 0 a menos que $\sigma_x \neq \tau_x$ e $\sigma_y \neq \tau_y$ com alinhamentos opostos, caso em que vale $+4 \ge 0$. Como $J_{xy} \ge 0$, a condição de reticulado de FKG é satisfeita!

## Exemplo resolvido

Considere um sistema de Ising ferromagnético de dois spins com $J > 0$ e $h = 0$ (onde $\langle \sigma_1 \rangle = \langle \sigma_2 \rangle = 0$ e $\langle \sigma_1 \sigma_2 \rangle = \tanh(\beta J)$). Verifique a GKS-II para $A = \{1\}$ e $B = \{2\}$:
$$\langle \sigma_1 \sigma_2 \rangle - \langle \sigma_1 \rangle\langle \sigma_2 \rangle = \tanh(\beta J) - 0 = \tanh(\beta J) > 0.$$
Agora verifique a desigualdade de FKG para os dois indicadores crescentes $f(\sigma) = \mathbf{1}_{\{\sigma_1 = +1\}}$ e $g(\sigma) = \mathbf{1}_{\{\sigma_2 = +1\}}$ com $\beta J = \ln 2$ (onde $\tanh(\beta J) = 0,6$): $\langle f \rangle = \langle g \rangle = 0,5$, enquanto $\langle fg \rangle = \mu(+, +) = \frac{1 + \tanh(\beta J)}{4} = \frac{1,6}{4} = 0,40$. De fato, $\langle fg \rangle - \langle f \rangle\langle g \rangle = 0,40 - 0,25 = 0,15 > 0$.

## Contraexemplo

Tanto o **ferromagnetismo** ($J_{xy} \ge 0$) quanto a **monotonicidade dos observáveis** são estritamente necessários! Primeiro, tome um par de dois spins **antiferromagnético** com $J = -1 < 0$, $h = 0$ e $\beta = 1$: então $\langle \sigma_1 \sigma_2 \rangle = \tanh(-1) \approx -0,7616 < 0$, violando AMBAS a GKS-I e a GKS-II (e violando a condição de reticulado de FKG, pois $\sigma = (+,-)$, $\tau = (-,+)$ dá $\mu(+,+)\mu(-,-) < \mu(+,-)\mu(-,+)$!). Segundo, mesmo para um modelo ferromagnético ($J > 0$), se $h < 0$ então $\langle \sigma_1 \rangle < 0$ viola a GKS-I (embora a FKG ainda valha para observáveis crescentes!).

### Erro comum

Os estudantes às vezes confundem a GKS-II com a FKG e supõem que $\langle \sigma_1 \sigma_2 \rangle \ge \langle \sigma_1 \rangle\langle \sigma_2 \rangle$ exige $h \ge 0$. Na verdade, como $f(\sigma) = \sigma_1$ e $g(\sigma) = \sigma_2$ são ambas funções crescentes dos spins, a desigualdade de FKG prova $\operatorname{Cov}(\sigma_1, \sigma_2) \ge 0$ para **todos** os campos reais $h \in \mathbb{R}$ (positivos OU negativos); apenas a GKS-I ($\langle \sigma_A \rangle \ge 0$) e os monômios de ordem superior da GKS-II (como $\sigma_1\sigma_2$, que NÃO é crescente!) exigem $h \ge 0$.

## Conceitos relacionados

Esta aula se baseia em Modelos de spin em reticulados e medidas de Gibbs de volume finito. É uma ferramenta central para provar monotonicidade de temperaturas críticas, existência de limites de volume infinito e critérios de unicidade em mecânica estatística.
