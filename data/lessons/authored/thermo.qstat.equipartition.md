# Teorema da equipartição e sua falha quântica

Na mecânica estatística clássica, cada termo quadrático independente no hamiltoniano de um sistema — seja o momento translacional $p_x^2/(2m)$, o momento angular rotacional $L_x^2/(2I)$ ou o potencial harmônico de mola $\frac{1}{2}kx^2$ — carrega exatamente a mesma energia média $\frac{1}{2}k_B T$. Esse **teorema da equipartição** prevê sem esforço as capacidades térmicas dos gases ideais e a lei de Dulong-Petit para sólidos, mas sua falha espetacular em baixas temperaturas forneceu uma das primeiras provas experimentais de que a energia é quantizada.

## Graus de liberdade quadráticos e energia média

Se um hamiltoniano clássico contém $f$ termos quadráticos independentes $c_j \xi_j^2$, então, no equilíbrio canônico à temperatura $T$, cada um contribui com $\frac{1}{2}k_B T$ para a energia média:
$$\langle E \rangle = \frac{f}{2} k_B T, \qquad U = \frac{f}{2} nRT.$$

## Capacidades térmicas molares de gases e sólidos de Dulong-Petit

Derivando $U = \frac{f}{2}nRT$, obtêm-se as capacidades térmicas molares clássicas e o índice adiabático:
$$C_V = \frac{f}{2}R, \qquad C_P = \left(\frac{f}{2} + 1\right)R, \qquad \gamma = 1 + \frac{2}{f}.$$
Gases monoatômicos têm $f = 3$ ($C_V = \frac{3}{2}R$, $\gamma = 5/3$); gases diatômicos lineares rígidos acrescentam dois eixos de rotação, dando $f = 5$ ($C_V = \frac{5}{2}R$, $\gamma = 7/5$); um cristal 3D de $N$ átomos tem 3 termos quadráticos cinéticos mais 3 elásticos por átomo ($f = 6$), o que produz a **lei de Dulong-Petit** $C_V = 3R \approx 24,94\text{ J/(mol}\cdot\text{K)}$.

## Congelamento quântico dos modos rotacionais e vibracionais

Um modo quântico com espaçamento de níveis $\Delta E$ congela sempre que $k_B T \ll \Delta E$, contribuindo exponencialmente pouco para a capacidade térmica ($\propto e^{-\Delta E/(k_B T)}$). Para o gás $\text{H}_2$, os níveis rotacionais congelam abaixo de $\Theta_{\text{rot}} \approx 85\text{ K}$ ($C_V \to \frac{3}{2}R$), enquanto a vibração permanece congelada até $\Theta_{\text{vib}} \approx 6100\text{ K}$ ($C_V \to \frac{7}{2}R$).

## Definição

**Teorema da equipartição**: para qualquer coordenada canônica $\xi$ que apareça em $H$ apenas como $c \xi^2$ ($c > 0$), tem-se $\langle c\xi^2 \rangle = \frac{1}{2}k_B T$ ($\text{J}$). A contagem de graus ativos $f$ é adimensional, $C_V$ tem unidade $\text{J/(mol}\cdot\text{K)}$ e $\Theta_{\text{vib}} = \hbar\omega/k_B$ tem unidade $\text{K}$.

## Dedução

Considere um termo quadrático do hamiltoniano $\varepsilon(\xi) = c\xi^2$ integrado em $(-\infty, \infty)$. Seu fator canônico em $Z$ é $Z_\xi = \int_{-\infty}^{\infty} e^{-\beta c \xi^2}\,d\xi = \sqrt{\pi/(\beta c)} \propto \beta^{-1/2}$. Derivando $\ln Z_\xi = -\frac{1}{2}\ln\beta + \text{const}$, obtém-se
$$\langle c\xi^2 \rangle = -\frac{\partial \ln Z_\xi}{\partial \beta} = \frac{1}{2\beta} = \frac{1}{2}k_B T.$$
Somando sobre $f$ termos quadráticos independentes, resulta $U = \frac{f}{2}Nk_B T$ e $C_V = \frac{f}{2}R$.

## Exemplo resolvido

Uma molécula de gás ideal triatômica não linear (como $\text{H}_2\text{O}$) a temperatura moderada tem 3 modos translacionais, 3 modos rotacionais e 1 modo vibracional ativo (2 termos quadráticos: cinético mais potencial). Determine $f$, $C_V$, $C_P$ e $\gamma$ usando $R = 8,314\text{ J/(mol}\cdot\text{K)}$.

Contando os termos quadráticos, obtém-se $f = 3 + 3 + 2 = 8$. Portanto:
$$C_V = \frac{8}{2}R = 4R = 33,26\text{ J/(mol}\cdot\text{K)}, \qquad C_P = 5R = 41,57\text{ J/(mol}\cdot\text{K)}, \qquad \gamma = \frac{5}{4} = 1,25.$$
Verificação dimensional: $R$ tem unidade $\text{J/(mol}\cdot\text{K)}$ e $\gamma$ é adimensional.

## Casos limites e validade

No limite clássico de altas temperaturas $k_B T \gg \Delta E$, as somas discretas se aproximam de integrais gaussianas e a equipartição vale com boa precisão. No limite de baixas temperaturas $T \to 0$, todo modo discreto congela e $C_V \to 0$, corrigindo a violação da terceira lei pela equipartição clássica e a catástrofe ultravioleta do corpo negro. Para potenciais não quadráticos $V(x) = c|x|^p$, o teorema generalizado fornece $\langle V \rangle = k_B T / p$.

### Erro comum

Atribuir $\frac{1}{2}k_B T$ em vez de $k_B T$ a cada modo *vibracional* ativo esquece que um oscilador harmônico tem *dois* termos quadráticos — energia cinética $p^2/(2m)$ e energia potencial $\frac{1}{2}m\omega^2 x^2$ — contribuindo com $2 \times \frac{1}{2}k_B T = k_B T$ por modo vibracional.

## Conceitos relacionados

Esta aula se baseia em Função de partição canônica e energia livre e em Capacidades térmicas a volume e pressão constantes.
