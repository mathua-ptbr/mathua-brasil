# Potencial químico e equilíbrio difusivo

Assim como a temperatura governa a direção do fluxo de calor e a pressão governa a expansão mecânica, o **potencial químico** $\mu$ governa o fluxo de partículas através de fronteiras permeáveis, interfaces de fase e reações químicas. Sempre que dois sistemas à mesma temperatura podem trocar partículas, a matéria se move espontaneamente do $\mu$ mais alto para o $\mu$ mais baixo até que seus potenciais químicos se igualem. Para uma substância de um único componente, $\mu$ é simplesmente a energia livre de Gibbs por partícula (ou por mol).

## Potencial químico de um gás ideal

Como $(\partial \mu / \partial P)_T = v = RT/P$ para um mol de um gás ideal, integrando a temperatura constante de uma pressão de referência $P^0$ até a pressão $P$ obtém-se
$$\mu(T, P) = \mu^0(T) + RT \ln\!\left(\frac{P}{P^0}\right) = \mu^0(T) + RT \ln\!\left(\frac{n_{\text{num}}}{n_{\text{num}}^0}\right).$$
Maior densidade ou pressão parcial eleva $\mu$, impulsionando as partículas a difundir para regiões de menor densidade.

## Equilíbrio difusivo e direção do fluxo de partículas

Considere dois subsistemas à mesma temperatura $T$ trocando $\delta N$ partículas do subsistema 1 para o subsistema 2 ($\delta N_2 = -\delta N_1 = \delta N$). A $(T, V)$ ou $(T, P)$ fixos, a variação da energia livre é
$$dG = \mu_1\,dN_1 + \mu_2\,dN_2 = (\mu_2 - \mu_1)\,dN \le 0.$$
Assim, o fluxo espontâneo ($dN > 0$ de 1 para 2) ocorre sempre que $\mu_1 > \mu_2$, e o equilíbrio difusivo exige $\mu_1 = \mu_2$.

## Equilíbrio barométrico e em campo externo

Em um potencial externo estático $U_{\text{ext}}(\mathbf{r})$ (como a gravidade $mgz$ ou o potencial eletrostático $q\phi$), o equilíbrio exige que o potencial químico *total* $\mu_{\text{tot}}(\mathbf{r}) = \mu_{\text{int}}(\mathbf{r}) + U_{\text{ext}}(\mathbf{r})$ seja espacialmente uniforme. Para um gás ideal isotérmico sob gravidade uniforme,
$$k_B T \ln\!\left(\frac{P(z)}{P_0}\right) + m g z = 0 \implies P(z) = P_0 \exp\!\left(-\frac{mgz}{k_B T}\right).$$

## Definição

O **potencial químico** $\mu$ é a grandeza intensiva conjugada ao número de partículas $N$ (unidade SI: $\text{J}$ por partícula, ou $\text{J/mol}$ quando conjugado a mols $n$; dimensão $\text{M L}^2\text{T}^{-2}$ ou $\text{M L}^2\text{T}^{-2}\text{N}^{-1}$). Ele satisfaz quatro definições equivalentes:
$$\mu = \left(\frac{\partial U}{\partial N}\right)_{S,V} = \left(\frac{\partial H}{\partial N}\right)_{S,P} = \left(\frac{\partial F}{\partial N}\right)_{T,V} = \left(\frac{\partial G}{\partial N}\right)_{T,P}.$$

## Dedução

A partir da diferencial fundamental da entropia $dS = \frac{1}{T}dU + \frac{P}{T}dV - \frac{\mu}{T}dN$, considere um sistema isolado dividido em duas câmaras rígidas (com $V_1, V_2$ fixos) separadas por uma membrana diatérmica e permeável a partículas, de modo que $U_1 + U_2 = U_{\text{tot}}$ e $N_1 + N_2 = N_{\text{tot}}$. Maximizar a entropia total $S_{\text{tot}} = S_1 + S_2$ fornece
$$dS_{\text{tot}} = \left(\frac{1}{T_1} - \frac{1}{T_2}\right)dU_1 - \left(\frac{\mu_1}{T_1} - \frac{\mu_2}{T_2}\right)dN_1 = 0.$$
Igualando ambos os coeficientes a zero, obtém-se $T_1 = T_2 = T$ e $\mu_1 = \mu_2$. Quando $T_1 = T_2 = T$ mas $\mu_1 \neq \mu_2$, $dS_{\text{tot}} = (\mu_1 - \mu_2)\,dN_2 / T \ge 0$, provando que as partículas fluem do $\mu$ mais alto para o $\mu$ mais baixo.

## Exemplo resolvido

Um gás ideal a $T = 300\text{ K}$ ($R = 8.314\text{ J/(mol}\cdot\text{K)}$) é comprimido isotermicamente de $P_1 = 100\text{ kPa}$ para $P_2 = 400\text{ kPa}$. Calcule a variação do potencial químico molar $\Delta \mu$. Calcule também a altura $z$ na qual o nitrogênio isotérmico ($M = 0.028\text{ kg/mol}$, $g = 9.8\text{ m/s}^2$) cai para $1/e$ de sua pressão ao nível do mar a $300\text{ K}$.

Usando $\ln 4 = 2\ln 2 \approx 1.3863$:
$$\Delta \mu = RT\ln\!\left(\frac{P_2}{P_1}\right) = (8.314)(300)\ln 4 = 2494.2 \times 1.3863 = 3458\text{ J/mol}.$$
Para a altura de escala barométrica $H = RT/(Mg)$ em que $P(H) = P_0 e^{-1}$:
$$H = \frac{RT}{Mg} = \frac{8.314 \times 300}{0.028 \times 9.8} = \frac{2494.2}{0.2744} = 9090\text{ m} \approx 9.09\text{ km}.$$
Verificação dimensional: $[\text{J/(mol}\cdot\text{K)}]\cdot\text{K} / [(\text{kg/mol})(\text{m/s}^2)] = (\text{kg}\cdot\text{m}^2/\text{s}^2)/(\text{kg}\cdot\text{m/s}^2) = \text{m}$.

## Casos limites e validade

No limite clássico diluído ($P \to 0$ a $T$ fixa), $\mu(T, P) \to -\infty$, refletindo o enorme ganho de entropia ao adicionar uma partícula a uma caixa quase vazia. No limite denso ou de degenerescência quântica, o $\mu$ clássico do gás ideal deixa de valer: os férmions empurram $\mu$ para valores positivos até a energia de Fermi $\varepsilon_F > 0$, enquanto os bósons ideais obedecem $\mu \le 0$.

### Erro comum

Supor que o potencial químico é sempre positivo ou pensar que as partículas sempre difundem em direção à menor concentração, mesmo em um campo externo, ignora a energia potencial externa: na atmosfera terrestre ou através de uma membrana celular carregada, o equilíbrio iguala $\mu_{\text{int}} + U_{\text{ext}}$, mantendo gradientes de concentração fortes de forma permanente.

## Conceitos relacionados

Esta aula se apoia na energia livre de Gibbs e no equilíbrio a $T$ e $P$ constantes. Ela leva diretamente à Extensividade e à relação de Gibbs-Duhem, à Lei da ação das massas em termodinâmica química, ao Ensemble grande canônico e grande potencial e ao Potencial de membrana, equações de Nernst e Goldman.
