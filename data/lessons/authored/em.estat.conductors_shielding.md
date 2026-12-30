# Equilíbrio eletrostático em condutores e blindagem

Um condutor ideal contém um reservatório ilimitado de portadores de carga móveis, livres para se mover sob qualquer campo elétrico não nulo. No equilíbrio eletrostático, o fluxo macroscópico de carga cessa, forçando o campo elétrico interior a se anular identicamente. Essa única condição determina todas as propriedades eletrostáticas dos metais: a carga líquida em excesso reside exclusivamente nas fronteiras, todo o corpo condutor fica a um potencial uniforme, as linhas de campo elétrico externas encontram a superfície perpendicularmente e um invólucro condutor fechado blinda sua cavidade interna contra campos estáticos externos (uma gaiola de Faraday). Essas propriedades valem em escalas de comprimento muito maiores que o espaçamento atômico e em tempos maiores que o tempo de relaxação de carga do condutor.

## Campo elétrico na superfície imediatamente externa a um condutor

Como $\mathbf{E} = \mathbf{0}$ no interior do metal e qualquer componente tangencial provocaria correntes superficiais, o campo elétrico imediatamente externo a um condutor com densidade superficial de carga local $\sigma$ é estritamente normal à superfície, com módulo
$$E_{\perp} = \frac{\sigma}{\varepsilon_0}\hat{\mathbf{n}},$$
onde $\hat{\mathbf{n}}$ é o vetor unitário normal, apontando para fora do condutor em direção ao vácuo. Observe o fator dois em comparação com uma lâmina isolante isolada ($\sigma/(2\varepsilon_0)$), que surge porque as linhas de campo emergem apenas do lado exterior.

## Cargas induzidas na cavidade e nas superfícies externas de uma casca condutora

Considere uma casca condutora oca com carga líquida $Q_{\text{shell}}$ que encerra uma cavidade contendo uma carga puntiforme $q_{\text{cav}}$. Traçar uma superfície gaussiana completamente dentro da parede condutora, onde $\mathbf{E} = \mathbf{0}$, força a carga total encerrada a se anular:
$$q_{\text{inner}} + q_{\text{cav}} = 0 \implies q_{\text{inner}} = -q_{\text{cav}}.$$
Pela conservação de carga no condutor, a carga restante migra para a superfície externa:
$$q_{\text{outer}} = Q_{\text{shell}} - q_{\text{inner}} = Q_{\text{shell}} + q_{\text{cav}}.$$

## Compartilhamento de carga entre esferas condutoras conectadas

Quando duas esferas condutoras distantes, de raios $R_1$ e $R_2$, carregando cargas iniciais $Q_1$ e $Q_2$, são conectadas por um fio condutor fino, a carga flui até que ambas as esferas compartilhem um mesmo potencial comum $V_1 = V_2$. Desprezando a indução mútua quando a separação entre elas excede em muito $R_1 + R_2$, $k_e q_1'/R_1 = k_e q_2'/R_2$ com $q_1' + q_2' = Q_{\text{tot}} = Q_1 + Q_2$ fornece
$$q_1' = Q_{\text{tot}}\frac{R_1}{R_1 + R_2}, \qquad q_2' = Q_{\text{tot}}\frac{R_2}{R_1 + R_2}.$$
A esfera menor retém menos carga total, mas maior densidade superficial de carga $\sigma \propto 1/R$ e campo elétrico superficial mais intenso.

## Definição

Equilíbrio eletrostático em um condutor significa que a densidade de corrente macroscópica se anula ($\mathbf{J} = \mathbf{0}$) em toda a região condutora $\Omega_c$, exigindo $\mathbf{E}(\mathbf{r}) = \mathbf{0}$ para todo $\mathbf{r} \in \Omega_c$. A densidade superficial de carga $\sigma = dQ/dA$ tem unidade SI $\text{C/m}^2$ (dimensão $\text{I}\cdot\text{T}\cdot\text{L}^{-2}$). O vetor unitário normal externo $\hat{\mathbf{n}}$ aponta do metal para o espaço livre ao redor, fixando o sinal de $\sigma = \varepsilon_0 \mathbf{E}\cdot\hat{\mathbf{n}}$.

## Dedução

Aplique a lei de Gauss a uma caixinha cilíndrica infinitesimal de área de seção transversal $\Delta A$ atravessando uma superfície condutora, com sua face inferior dentro do metal e a face superior imediatamente fora. Dentro do condutor, $\mathbf{E} = \mathbf{0}$ implica $\rho = \varepsilon_0 \nabla\cdot\mathbf{E} = 0$, de modo que não existe carga volumétrica no interior. À medida que a altura da caixinha tende a zero, o fluxo através da parede lateral se anula e o fluxo através da face inferior é zero porque $\mathbf{E}_{\text{in}} = \mathbf{0}$. Apenas a face superior contribui com $\Phi_E = E_{\perp}\Delta A$. Igualando a $Q_{\text{enc}}/\varepsilon_0 = \sigma \Delta A / \varepsilon_0$, obtém-se $E_{\perp} = \sigma/\varepsilon_0$. Enquanto isso, uma pequena espira retangular atravessando a superfície com $\oint \mathbf{E}\cdot d\mathbf{l} = 0$ força $E_{\parallel,\text{out}} = E_{\parallel,\text{in}} = 0$, provando que a superfície é uma equipotencial.

## Exemplo resolvido

Uma esfera condutora oca neutra ($Q_{\text{shell}} = 0$) encerra uma cavidade contendo $q_{\text{cav}} = +6,0\,\mu\text{C}$. Uma carga adicional de $+4,0\,\mu\text{C}$ é então colocada na própria casca. Encontre $q_{\text{inner}}$ e $q_{\text{outer}}$. Encontre também o campo elétrico imediatamente externo à superfície externa se o raio externo for $R = 0,25\text{ m}$.

1. Carga na superfície da cavidade interna: $q_{\text{inner}} = -q_{\text{cav}} = -6,0\,\mu\text{C}$.
2. Carga na superfície externa: $q_{\text{outer}} = Q_{\text{shell}} + q_{\text{cav}} = 4,0 + 6,0 = +10,0\,\mu\text{C}$.
3. Densidade superficial de carga externa: $\sigma_{\text{outer}} = q_{\text{outer}}/(4\pi R^2) = (10,0 \times 10^{-6}) / (4\pi \times 0,0625) = 1,273 \times 10^{-5}\text{ C/m}^2$.
4. Campo imediatamente externo: $E = \sigma_{\text{outer}}/\varepsilon_0 = k_e q_{\text{outer}}/R^2 = (9 \times 10^9)(10 \times 10^{-6})/0,0625 = 1,44 \times 10^6\text{ N/C}$.
Verificação de unidades: $(\text{C/m}^2)/(\text{C}^2/(\text{N}\cdot\text{m}^2)) = \text{N/C}$.

## Casos limites e validade

- **Blindagem de cavidade vazia ($q_{\text{cav}} = 0$):** Qualquer distribuição de carga externa induz cargas superficiais apenas na superfície externa; a cavidade permanece a potencial constante com $\mathbf{E} = \mathbf{0}$ em todo o seu interior (blindagem de Faraday).
- **Limites não estáticos e de condutor ruim:** Campos magnéticos de baixa frequência penetram gaiolas não ferromagnéticas e, em materiais de condutividade finita com tempo de relaxação $\tau = \varepsilon/\sigma_c$, o equilíbrio só se estabelece após $t \gg \tau$.

### Erro comum

Usar $E = \sigma/(2\varepsilon_0)$ em vez de $E = \sigma/\varepsilon_0$ imediatamente externo a uma superfície condutora, ou supor que mover $q_{\text{cav}}$ para fora do centro dentro de uma cavidade esférica torna o campo elétrico exterior assimétrico (a carga na superfície externa permanece uniforme em uma casca esférica, independentemente de onde $q_{\text{cav}}$ esteja em seu interior).

## Conceitos relacionados

Esta aula se baseia na lei de Gauss para o fluxo elétrico e em Potencial elétrico e campos eletrostáticos conservativos. Ela fornece a base para os Teoremas de unicidade para potenciais eletrostáticos e Capacitância e associação de capacitores.
