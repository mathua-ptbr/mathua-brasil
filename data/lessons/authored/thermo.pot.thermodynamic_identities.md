# Funções de resposta e identidades termodinâmicas

Quanto um sólido se expande ao ser aquecido, quanto ele se contrai ao ser comprimido e quanto calor ele absorve por kelvin? Essas três medições de laboratório definem as **funções de resposta**: expansividade térmica $\alpha$, compressibilidade isotérmica $\kappa_T$ e capacidades térmicas $C_P$ e $C_V$. Notavelmente, as identidades termodinâmicas derivadas das relações de Maxwell vinculam essas constantes de material aparentemente independentes de forma tão estreita que medir três delas determina a quarta para toda substância na natureza.

## Diferença geral de capacidade térmica C_P - C_V

Para qualquer fluido homogêneo ou sólido isotrópico de volume $V$ à temperatura $T$, a diferença entre as capacidades térmicas a pressão constante e a volume constante obedece à identidade universal
$$C_P - C_V = \frac{T V \alpha^2}{\kappa_T},$$
onde $\alpha = \frac{1}{V}(\partial V/\partial T)_P$ e $\kappa_T = -\frac{1}{V}(\partial V/\partial P)_T$. Como $T > 0$, $V > 0$, $\alpha^2 \ge 0$ e a estabilidade mecânica exige $\kappa_T > 0$, temos sempre $C_P \ge C_V$.

## Razão entre compressibilidade isotérmica e adiabática

A compressibilidade adiabática $\kappa_S = -\frac{1}{V}(\partial V/\partial P)_S$ está relacionada a $\kappa_T$ pela razão exata
$$\frac{\kappa_T}{\kappa_S} = \frac{C_P}{C_V} = \gamma \ge 1, \qquad B_S = \gamma B_T.$$
Comprimir um material adiabaticamente retém calor e eleva sua temperatura, adicionando pressão térmica que o torna mais rígido ($B_S \ge B_T$, $\kappa_S \le \kappa_T$).

## Identidades de expansão térmica e trabalho isotérmico

A regra cíclica das derivadas parciais $(\partial P/\partial T)_V (\partial T/\partial V)_P (\partial V/\partial P)_T = -1$ liga a inclinação da pressão isocórica diretamente a $\alpha$ e $\kappa_T$:
$$\left(\frac{\partial P}{\partial T}\right)_V = \frac{\alpha}{\kappa_T}.$$
Assim, aquecer um líquido ou sólido confinado a volume fixo em $\Delta T$ gera pressão térmica $\Delta P \approx (\alpha / \kappa_T)\Delta T$.

## Definição

A **expansividade térmica isobárica** $\alpha = \frac{1}{V}(\partial V/\partial T)_P$ tem unidades SI $\text{K}^{-1}$, a **compressibilidade isotérmica** $\kappa_T = -\frac{1}{V}(\partial V/\partial P)_T$ e a **compressibilidade adiabática** $\kappa_S = -\frac{1}{V}(\partial V/\partial P)_S$ têm unidades SI $\text{Pa}^{-1}$ e as capacidades térmicas totais $C_P, C_V$ têm unidades SI $\text{J/K}$.

## Dedução

Expresse a entropia $S(T, V)$ e derive em relação a $T$ a $P$ constante:
$$C_P = T\left(\frac{\partial S}{\partial T}\right)_P = T\left(\frac{\partial S}{\partial T}\right)_V + T\left(\frac{\partial S}{\partial V}\right)_T\left(\frac{\partial V}{\partial T}\right)_P = C_V + T\left(\frac{\partial P}{\partial T}\right)_V \left(\frac{\partial V}{\partial T}\right)_P,$$
onde o último passo usou a relação de Maxwell $(\partial S/\partial V)_T = (\partial P/\partial T)_V$. Agora aplique a regra cíclica $(\partial P/\partial T)_V = -(\partial V/\partial T)_P / (\partial V/\partial P)_T = \alpha / \kappa_T$, e substitua $(\partial V/\partial T)_P = \alpha V$:
$$C_P - C_V = T\left(\frac{\alpha}{\kappa_T}\right)(\alpha V) = \frac{T V \alpha^2}{\kappa_T}.$$
De modo análogo, usando razões de jacobianos $\frac{\kappa_S}{\kappa_T} = \frac{(\partial V/\partial P)_S}{(\partial V/\partial P)_T} = \frac{(\partial S/\partial T)_V}{(\partial S/\partial T)_P} = \frac{C_V}{C_P}$ prova-se que $\kappa_T/\kappa_S = \gamma$.

## Exemplo resolvido

Um bloco de metal de volume $V = 1,00 \times 10^{-4}\text{ m}^3$ a $T = 300\text{ K}$ tem $\alpha = 6,0 \times 10^{-5}\text{ K}^{-1}$, $\kappa_T = 1,2 \times 10^{-11}\text{ Pa}^{-1}$ e $C_P = 360\text{ J/K}$. Encontre $C_P - C_V$ e a elevação de pressão térmica se aquecido em $\Delta T = 10\text{ K}$ a volume constante.

Substitua na identidade geral da capacidade térmica:
$$C_P - C_V = \frac{T V \alpha^2}{\kappa_T} = \frac{300 \times (1,00 \times 10^{-4}) \times (6,0 \times 10^{-5})^2}{1,2 \times 10^{-11}} = \frac{1,08 \times 10^{-10}}{1,2 \times 10^{-11}} = 9,0\text{ J/K}.$$
Portanto $C_V = 351\text{ J/K}$. A volume constante,
$$\Delta P \approx \frac{\alpha}{\kappa_T}\Delta T = \frac{6,0 \times 10^{-5}\text{ K}^{-1}}{1,2 \times 10^{-11}\text{ Pa}^{-1}}(10\text{ K}) = 5,0 \times 10^7\text{ Pa} = 50\text{ MPa}.$$
Verificação dimensional: $\text{K}\cdot\text{m}^3\cdot\text{K}^{-2}/\text{Pa}^{-1} = \text{Pa}\cdot\text{m}^3/\text{K} = \text{J/K}$.

## Casos limites e validade

Para um gás ideal, $\alpha = 1/T$ e $\kappa_T = 1/P$, dando $C_P - C_V = TV(1/T^2)/(1/P) = PV/T = nR$, recuperando identicamente a relação de Mayer. Para a água a $4^{\circ}\text{C}$, $\alpha = 0$, então $C_P = C_V$ e $\kappa_S = \kappa_T$ exatamente. Quando $T \to 0\text{ K}$, $\alpha \to 0$ mais rápido que $C_V$, então $(C_P - C_V)/C_V \to 0$. Próximo a um ponto crítico, tanto $\alpha$ quanto $\kappa_T$ divergem, enquanto $C_P$ diverge mais fortemente que $C_V$.

### Erro comum

Supor que $C_P - C_V = nR$ para líquidos ou sólidos superestima a diferença drasticamente — para matéria condensada, $TV\alpha^2/\kappa_T$ é tipicamente apenas alguns por cento de $C_P$ porque $\alpha$ é pequeno. Use $TV\alpha^2/\kappa_T$ sempre que o material não for um gás ideal.

## Conceitos relacionados

Esta aula se baseia nas relações termodinâmicas de Maxwell e nas capacidades térmicas a volume e pressão constantes.
