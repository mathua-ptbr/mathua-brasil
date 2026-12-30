# Estados de Gibbs de volume infinito e equações DLR

Em qualquer caixa finita $\Lambda \Subset \mathbb{Z}^d$, a função de partição $Z_\Lambda^\eta$ é uma soma finita de exponenciais analíticas, de modo que transições de fase e quebra espontânea de simetria são matematicamente impossíveis. No entanto, no reticulado infinito $\mathbb{Z}^d$, o hamiltoniano total $H(\sigma) = -J\sum_{\langle x, y\rangle}\sigma_x\sigma_y$ diverge e a fórmula de Boltzmann $Z^{-1}e^{-\beta H(\sigma)}$ não tem sentido! Dobrushin, Lanford e Ruelle (DLR) resolveram essa crise fundacional caracterizando os estados de equilíbrio de volume infinito **condicionalmente**: uma medida de probabilidade $\mu$ sobre $\Omega = \{-1, +1\}^{\mathbb{Z}^d}$ é um estado de Gibbs se sua distribuição condicional dentro de todo subvolume finito $\Lambda$, dados os spins fora de $\Lambda$, coincide com o núcleo de Gibbs exato de volume finito $\gamma_\Lambda$.

## Consistência das especificações de Gibbs e a condição DLR

Para todo $\Lambda \Subset \mathbb{Z}^d$ finito, a medida de Gibbs de volume finito $\gamma_\Lambda(\cdot \mid \eta)$ é um núcleo de probabilidade de $\Omega$ (com a $\sigma$-álgebra $\mathcal{F}_{\Lambda^c}$ fora de $\Lambda$) para $\Omega$. Como as energias são aditivas em regiões disjuntas, esses núcleos satisfazem a **propriedade de torre de consistência**: sempre que $\Delta \subset \Lambda \Subset \mathbb{Z}^d$, integrar $\gamma_\Delta$ contra $\gamma_\Lambda$ recupera $\gamma_\Lambda$ ($\gamma_\Lambda \gamma_\Delta = \gamma_\Lambda$). Uma medida de probabilidade de volume infinito $\mu \in \mathcal{M}_1(\Omega)$ satisfaz as **equações DLR** se $\mu \gamma_\Lambda = \mu$ para todo $\Lambda \Subset \mathbb{Z}^d$ finito, isto é, para todo observável local limitado $f$,
$$\int_\Omega f(\omega)\,d\mu(\omega) = \int_\Omega \left(\sum_{\sigma_\Lambda \in \Omega_\Lambda} f(\sigma_\Lambda \eta_{\Lambda^c})\,\gamma_\Lambda(\sigma_\Lambda \mid \eta)\right) d\mu(\eta).$$

## Existência por compacidade e estrutura convexa de G(gamma)

Como o espaço de spin único $\{-1, +1\}$ é finito, o teorema de Tychonoff torna o espaço produto infinito $\Omega = \{-1, +1\}^{\mathbb{Z}^d}$ compacto na topologia produto; pelo teorema de Prokhorov (Banach-Alaoglu), o espaço de medidas de probabilidade $\mathcal{M}_1(\Omega)$ é fracamente compacto. Extrair um ponto limite fraco das medidas de volume finito $\gamma_{\Lambda_n}(\cdot \mid \eta)$ quando $\Lambda_n \uparrow \mathbb{Z}^d$ prova que o conjunto $\mathcal{G}(\gamma)$ dos estados de Gibbs DLR é **sempre não vazio** para interações de alcance finito. Além disso, $\mathcal{G}(\gamma)$ é um simplex de Choquet convexo: seus pontos extremos são as fases termodinâmicas puras (caracterizadas pela $\sigma$-álgebra de cauda trivial $\mathcal{F}_\infty$).

## Coexistência de fases como não unicidade dos estados DLR

Uma **transição de fase de primeira ordem** é rigorosamente definida como $|\mathcal{G}(\gamma)| > 1$: múltiplas medidas de probabilidade distintas de volume infinito satisfazem exatamente as mesmas equações condicionais DLR locais! Para o modelo de Ising ferromagnético 2D com $h = 0$ e baixa temperatura ($\beta > \beta_c$), tomar $\Lambda_n \uparrow \mathbb{Z}^2$ com condições de contorno todas-mais produz um estado puro $\mu^+$ com $\langle \sigma_0 \rangle_{\mu^+} = m^{*}(\beta) > 0$, enquanto condições de contorno todas-menos produzem $\mu^-$ com $\langle \sigma_0 \rangle_{\mu^-} = -m^{*}(\beta) < 0$. Qualquer combinação convexa $\alpha\mu^+ + (1-\alpha)\mu^-$ ($\alpha \in [0, 1]$) também é um estado de Gibbs DLR.

## Definição

Uma **especificação de Gibbs** para uma interação de alcance finito (ou absolutamente somável) sobre $\Omega = S^{\mathbb{Z}^d}$ ($S$ finito) é a família de núcleos de probabilidade de Boltzmann de volume finito $\{\gamma_\Lambda(\cdot \mid \eta)\}_{\Lambda \Subset \mathbb{Z}^d}$ satisfazendo a consistência $\gamma_\Lambda\gamma_\Delta = \gamma_\Lambda$ sempre que $\Delta \subset \Lambda$. Uma medida de probabilidade $\mu \in \mathcal{M}_1(\Omega)$ é um **estado de Gibbs de volume infinito** ($\mu \in \mathcal{G}(\gamma)$) se satisfaz as **equações DLR**:
$$\mu(\cdot \mid \mathcal{F}_{\Lambda^c})(\eta) = \gamma_\Lambda(\cdot \mid \eta) \quad \mu\text{-q.c.}, \qquad \text{equivalentemente } \mu\gamma_\Lambda = \mu \text{ para todo }\Lambda \Subset \mathbb{Z}^d.$$

## Teorema

**Existência e Convexidade dos Estados de Gibbs DLR.** Seja $\gamma = \{\gamma_\Lambda\}_{\Lambda \Subset \mathbb{Z}^d}$ a especificação de Gibbs de uma interação de alcance finito sobre $\Omega = S^{\mathbb{Z}^d}$ com espaço de spin finito $S$. Então:
1. Para qualquer condição de contorno $\eta \in \Omega$ e qualquer sequência exaustiva $\Lambda_n \uparrow \mathbb{Z}^d$, todo ponto limite fraco $\mu$ de $\{\gamma_{\Lambda_n}(\cdot \mid \eta)\}_{n \ge 1}$ pertence a $\mathcal{G}(\gamma)$; em particular, $\mathcal{G}(\gamma) \neq \emptyset$.
2. $\mathcal{G}(\gamma)$ é um subconjunto convexo fracamente compacto não vazio de $\mathcal{M}_1(\Omega)$.

## Demonstração

Como $S$ é finito e discreto, $\Omega = S^{\mathbb{Z}^d}$ é compacto e metrizável na topologia produto; logo $\mathcal{M}_1(\Omega)$ é sequencialmente compacto na topologia fraca (convergência sobre toda função contínua $f \in C(\Omega)$). Assim, a sequência $\mu_n = \gamma_{\Lambda_n}(\cdot \mid \eta)$ tem pelo menos uma subsequência fracamente convergente $\mu_{n_k} \to \mu \in \mathcal{M}_1(\Omega)$.

Fixe um volume finito arbitrário $\Delta \Subset \mathbb{Z}^d$ e qualquer função contínua $f \in C(\Omega)$. Como a interação tem alcance finito $R$, o hamiltoniano condicional $H_\Delta^\zeta(\sigma_\Delta)$ depende apenas dos spins $\zeta_y$ a distância $R$ de $\Delta$, um conjunto finito! Portanto a função $(\gamma_\Delta f)(\zeta) = \sum_{\sigma_\Delta} f(\sigma_\Delta \zeta_{\Delta^c})\,\gamma_\Delta(\sigma_\Delta \mid \zeta)$ é ela própria uma função contínua em $C(\Omega)$ (quasilocalidade de $\gamma$). Como $\Lambda_{n_k} \uparrow \mathbb{Z}^d$, para todo $k$ suficientemente grande temos $\Delta \subset \Lambda_{n_k}$. Pela consistência da especificação $\gamma_{\Lambda_{n_k}}\gamma_\Delta = \gamma_{\Lambda_{n_k}}$,
$$\int_\Omega (\gamma_\Delta f)\,d\mu_{n_k} = (\gamma_{\Lambda_{n_k}}\gamma_\Delta f)(\eta) = (\gamma_{\Lambda_{n_k}} f)(\eta) = \int_\Omega f\,d\mu_{n_k}.$$
Passando ao limite $k \to \infty$ usando a convergência fraca $\mu_{n_k} \to \mu$ e a continuidade tanto de $f$ quanto de $\gamma_\Delta f$, obtém-se $\int_\Omega (\gamma_\Delta f)\,d\mu = \int_\Omega f\,d\mu$, provando $\mu\gamma_\Delta = \mu$. Logo $\mu \in \mathcal{G}(\gamma)$. A linearidade de $\mu \mapsto \mu\gamma_\Delta - \mu$ implica imediatamente que $\mathcal{G}(\gamma)$ é convexo e fracamente fechado dentro do compacto $\mathcal{M}_1(\Omega)$, portanto compacto.

## Exemplo resolvido

Verifique a equação DLR de sítio único ($\Lambda = \{0\}$) para o modelo de Ising de vizinhos mais próximos em $\mathbb{Z}^d$ com número de coordenação $z = 2d$, acoplamento $J > 0$ e campo externo $h = 0$. Dados os $z$ vizinhos mais próximos $\eta_y$ ($y \sim 0$) com soma $S_0(\eta) = \sum_{y \sim 0} \eta_y$, a esperança condicional de sítio único de $\sigma_0$ é
$$\gamma_{\{0\}}(\sigma_0 \mid \eta) = \frac{e^{\beta J S_0(\eta)} - e^{-\beta J S_0(\eta)}}{e^{\beta J S_0(\eta)} + e^{-\beta J S_0(\eta)}} = \tanh\!\bigl(\beta J S_0(\eta)\bigr).$$
No reticulado quadrado ($d = 2, z = 4$), se três vizinhos são $+1$ e um é $-1$, então $S_0(\eta) = 2$ e $\gamma_{\{0\}}(\sigma_0 = +1 \mid \eta) = \frac{e^{2\beta J}}{e^{2\beta J} + e^{-2\beta J}} = \frac{1}{1 + e^{-4\beta J}}$. Em $\beta J = 0.5$, $\mathbb{P}(\sigma_0 = +1 \mid S_0 = 2) = \frac{1}{1 + e^{-2}} \approx 0.8808$ e $\mathbb{E}[\sigma_0 \mid S_0 = 2] = \tanh(1) \approx 0.7616$. Integrar sobre $\eta$ fornece a identidade DLR exata $\langle \sigma_0 \rangle_\mu = \langle \tanh(\beta J \sum_{y \sim 0} \sigma_y) \rangle_\mu$.

## Contraexemplo

Se a **quasilocalidade** falha (por exemplo, uma interação de alcance infinito que NÃO é absolutamente somável ou um espaço de spin não compacto $S = \mathbb{R}$ sem potencial confinante), a existência DLR falha. Considere spins harmônicos sem massa $\phi_x \in \mathbb{R}$ em $\mathbb{Z}^2$ com interação $\frac{1}{2}\sum_{x \sim y}(\phi_x - \phi_y)^2$ (o campo livre gaussiano 2D). Como o passeio aleatório em $d = 2$ é recorrente, a variância de sítio único diverge logaritmicamente quando $\Lambda_n \uparrow \mathbb{Z}^2$ ($\operatorname{Var}_{\Lambda_n}(\phi_0) \sim \frac{1}{2\pi}\ln|\Lambda_n| \to \infty$), de modo que a sequência $\gamma_{\Lambda_n}(\cdot \mid 0)$ NÃO é tight e **nenhum estado de Gibbs de volume infinito existe** em $\mathbb{R}^{\mathbb{Z}^2}$!

### Erro comum

Os estudantes às vezes pensam que, como a mistura simétrica $\mu = \frac{1}{2}\mu^+ + \frac{1}{2}\mu^-$ satisfaz $\langle \sigma_0 \rangle_\mu = 0$ a baixa temperatura em 2D, ela representa uma fase paramagnética fisicamente desordenada. De fato, $\mu$ é uma mistura convexa **não extrema** cuja correlação de longo alcance $\lim_{|x| \to \infty}\langle \sigma_0 \sigma_x \rangle_\mu = (m^{*})^2 > 0$ falha a decomposição em aglomerados; qualquer amostra macroscópica real realiza uma única fase pura extrema $\mu^+$ ou $\mu^-$.

## Conceitos relacionados

Esta lição baseia-se em Modelos de spin em reticulado e medidas de Gibbs de volume finito. Ela fornece a base para o argumento de contorno de Peierls para a transição de fase do Ising 2D e Expansões de alta temperatura e em aglomerados.
