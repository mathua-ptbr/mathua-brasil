# Condução, convecção e difusão térmica

A termodinâmica clássica de equilíbrio nos diz quanto calor deve fluir entre dois reservatórios, mas nunca diz quão *rápido* a energia se move. A transferência de calor faz a ponte entre as leis de equilíbrio e a dinâmica de transporte: a condução transporta energia por meio de colisões microscópicas e vibrações da rede ao longo de um gradiente de temperatura, a convecção acopla a condução ao movimento macroscópico do fluido e a difusão térmica transiente governa a rapidez com que os perfis de temperatura se equilibram no interior de um corpo. Essas leis de meio contínuo valem sempre que as escalas de comprimento forem muito maiores que o caminho livre médio microscópico.

## Condução de Fourier em regime estacionário e resistência térmica

A lei de Fourier afirma que o fluxo de calor por condução é proporcional ao negativo do gradiente de temperatura: $\mathbf{q} = -k \nabla T$. Para condução unidimensional estacionária através de uma placa de espessura $L$, área de seção transversal $A$ e condutividade térmica $k$, a corrente de calor $\dot{Q}$ é
$$\dot{Q} = \frac{k A (T_1 - T_2)}{L} = \frac{T_1 - T_2}{R_{\text{th}}}, \qquad R_{\text{th}} = \frac{L}{k A}.$$
Assim como os resistores elétricos, placas em série compartilham a mesma corrente de calor $\dot{Q}$ e têm resistências térmicas aditivas $R_{\text{tot}} = \sum_i R_i$.

## Resfriamento convectivo newtoniano

Quando um fluido à temperatura ambiente de bulk $T_\infty$ escoa sobre uma superfície sólida à temperatura $T_s$, a transferência de calor por convecção é modelada pela **lei do resfriamento de Newton**:
$$\dot{Q} = h A (T_s - T_\infty), \qquad R_{\text{conv}} = \frac{1}{h A},$$
em que $h$ é o coeficiente de transferência de calor por convecção. Combinações em série de condução na parede e convecção na superfície somam resistências: $R_{\text{tot}} = R_{\text{cond}} + R_{\text{conv}}$.

## Difusividade térmica e escala de tempo de difusão

Combinando a lei de Fourier com a conservação local de energia, obtém-se a equação de difusão do calor $\partial T/\partial t = \alpha \nabla^2 T$, em que a **difusividade térmica** é
$$\alpha = \frac{k}{\rho c_p}.$$
A análise dimensional fornece o tempo característico para o calor se difundir ao longo de uma distância $L$ como $\tau \sim L^2 / \alpha$, de modo que a profundidade de penetração cresce como $\sqrt{\alpha t}$.

## Definição

A **corrente de calor** $\dot{Q} = dQ/dt$ tem unidade SI watt ($\text{W} = \text{J/s}$; dimensão $\text{M L}^2\text{T}^{-3}$). A **condutividade térmica** $k$ tem unidades $\text{W/(m}\cdot\text{K)}$, o **coeficiente convectivo** $h$ tem unidades $\text{W/(m}^2\cdot\text{K)}$, a **resistência térmica** $R_{\text{th}}$ tem unidades $\text{K/W}$ e a **difusividade térmica** $\alpha$ tem unidades $\text{m}^2/\text{s}$ (dimensão $\text{L}^2\text{T}^{-1}$), em que $\rho$ é a densidade de massa ($\text{kg/m}^3$) e $c_p$ é o calor específico ($\text{J/(kg}\cdot\text{K)}$).

## Dedução

Considere uma fatia fina de sólido de área $A$ e espessura $\Delta x$ ao longo do eixo $x$, sem fontes internas de calor. A taxa líquida de calor que entra na fatia é $\dot{Q}(x) - \dot{Q}(x + \Delta x) \approx -A(\partial q_x/\partial x)\Delta x$. Pela primeira lei a pressão constante, esse influxo líquido de calor eleva a energia térmica da fatia à taxa $(\rho A \Delta x) c_p (\partial T / \partial t)$. Substituindo a lei de Fourier $q_x = -k (\partial T / \partial x)$ para $k$ constante, obtém-se
$$\rho c_p \frac{\partial T}{\partial t} = k \frac{\partial^2 T}{\partial x^2} \implies \frac{\partial T}{\partial t} = \alpha \frac{\partial^2 T}{\partial x^2}, \qquad \alpha = \frac{k}{\rho c_p}.$$
No regime estacionário ($\partial T/\partial t = 0$), $\partial^2 T/\partial x^2 = 0$, de modo que $T(x)$ é linear ao longo de uma placa uniforme e $\dot{Q} = k A (T_1 - T_2)/L$.

## Exemplo resolvido

Uma placa de alumínio de espessura $L = 0,020\text{ m}$ e área $A = 0,50\text{ m}^2$ tem condutividade térmica $k = 200\text{ W/(m}\cdot\text{K)}$, densidade $\rho = 2700\text{ kg/m}^3$ e calor específico $c_p = 900\text{ J/(kg}\cdot\text{K)}$. Se suas faces são mantidas a $T_1 = 350\text{ K}$ e $T_2 = 310\text{ K}$, determine a corrente de calor estacionária $\dot{Q}$ e a escala de tempo de difusão térmica $\tau = L^2/\alpha$.

Para condução estacionária,
$$\dot{Q} = \frac{k A (T_1 - T_2)}{L} = \frac{200 \times 0,50 \times (350 - 310)}{0,020} = \frac{4000}{0,020} = 2,00 \times 10^5\text{ W}.$$
A difusividade térmica é
$$\alpha = \frac{k}{\rho c_p} = \frac{200}{2700 \times 900} = 8,23 \times 10^{-5}\text{ m}^2/\text{s}.$$
Assim, a escala de tempo de difusão ao longo de $L = 0,020\text{ m}$ é
$$\tau = \frac{L^2}{\alpha} = \frac{(0,020)^2}{8,23 \times 10^{-5}} = 4,86\text{ s}.$$
Verificação dimensional: $[\text{W/(m}\cdot\text{K)}]/[(\text{kg/m}^3)(\text{J/(kg}\cdot\text{K)})] = \text{m}^2/\text{s}$, logo $\text{m}^2/(\text{m}^2/\text{s}) = \text{s}$.

## Casos limites e validade

No limite estacionário $t \gg L^2/\alpha$, a curvatura transiente da temperatura decai exponencialmente e a fórmula linear de resistência de Fourier vale. No limite de parede fina ou alta condutividade ($L/k \ll 1/h$, número de Biot pequeno $\text{Bi} = hL/k \ll 1$), a resistência de condução interna é desprezível e o sólido resfria como um corpo concentrado espacialmente uniforme. Em altas temperaturas ou no vácuo, a radiação térmica ($\propto T^4$) torna-se essencial ao lado da condução e da convecção.

### Erro comum

Fazer a média das condutividades térmicas de duas placas em *série* diretamente como $(k_1 + k_2)/2$ fornece a corrente de calor errada; as condutividades se somam em paralelo, enquanto as *resistências* térmicas $L_i/(k_i A)$ se somam em série, o que significa que uma camada isolante com $k$ pequeno domina a resistência total.

## Conceitos relacionados

Esta aula se baseia em Calor, energia interna e a primeira lei e Equação do calor e separação de variáveis.
