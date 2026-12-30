# Transientes de carga e descarga em RC

Quando um resistor e um capacitor são conectados em série com um interruptor, as tensões e correntes não podem saltar instantaneamente para seus valores finais, pois alterar a tensão do capacitor exige mover uma carga finita através do resistor. Em vez disso, a lei das malhas de Kirchhoff produz uma equação diferencial linear de primeira ordem cujas soluções relaxam exponencialmente em direção ao equilíbrio numa escala de tempo característica $\tau = R C$. Essa única constante de tempo governa os tempos de subida da lógica digital, os filtros de áudio passa-baixa, os ciclos de recarga do flash de uma câmera e a dinâmica passiva de membrana em neurônios. O modelo RC concentrado permanece válido sempre que a autoindutância da malha for desprezível ($L/R \ll RC$) e a fiação for curta em comparação com os comprimentos de onda do sinal.

## Constante de tempo RC e corrente inicial de carga

Num circuito $RC$ em série alimentado por uma fonte CC ideal $\mathcal{E}$, o produto da resistência pela capacitância define a **constante de tempo**
$$\tau = R C.$$
Imediatamente após fechar o interruptor sobre um capacitor descarregado ($t = 0^+$, $q(0) = 0$), a tensão do capacitor é zero, de modo que ele age como um curto-circuito temporário e a corrente inicial atinge o pico $I_0 = \mathcal{E}/R$. À medida que $t \to \infty$, o capacitor se aproxima de $V_C = \mathcal{E}$ e a corrente cai a zero.

## Tensão exponencial do capacitor durante a carga e a descarga

- **Carga** de um capacitor inicialmente descarregado a partir de uma fonte CC $\mathcal{E}$:
$$V_C(t) = \mathcal{E}\bigl(1 - e^{-t/\tau}\bigr), \qquad q(t) = C\mathcal{E}\bigl(1 - e^{-t/\tau}\bigr), \qquad I(t) = \frac{\mathcal{E}}{R} e^{-t/\tau}.$$
- **Descarga** de um capacitor inicialmente com tensão $V_0$ através da resistência $R$:
$$V_C(t) = V_0 e^{-t/\tau}, \qquad I(t) = -\frac{V_0}{R} e^{-t/\tau}.$$
Após uma constante de tempo ($t = \tau$), um capacitor em descarga retém $e^{-1} \approx 36,8\%$ de sua tensão inicial, enquanto um capacitor em carga atinge $1 - e^{-1} \approx 63,2\%$ de $\mathcal{E}$.

## Meia-vida e balanço de energia em transientes RC

O tempo para a tensão de um capacitor em descarga cair pela metade (ou para um capacitor em carga percorrer metade da diferença restante) é
$$t_{1/2} = \tau \ln 2 \approx 0,6931\,\tau.$$
Durante um ciclo completo de carga de 0 a $\mathcal{E}$, a bateria fornece trabalho total $W_{\text{bat}} = Q_{\text{final}}\mathcal{E} = C\mathcal{E}^2$. Exatamente metade ($U_C = \frac{1}{2}C\mathcal{E}^2$) é armazenada no capacitor; a outra metade ($E_{\text{diss}} = \frac{1}{2}C\mathcal{E}^2$) é dissipada como calor de Joule no resistor — de forma completamente independente do valor de $R$!

## Definição

A constante de tempo RC é $\tau = R C$, com unidade SI segundo ($\text{s}$, dimensão $\text{T}$), pois $\Omega \cdot \text{F} = (\text{V/A})(\text{C/V}) = \text{C}/(\text{C/s}) = \text{s}$. A carga instantânea do capacitor $q(t)$ tem unidade $\text{C}$, a tensão do capacitor $V_C(t) = q(t)/C$ tem unidade $\text{V}$ e a corrente de carga $I(t) = dq/dt$ tem unidade $\text{A}$ (positiva ao adicionar carga à placa positiva).

## Dedução

Aplique a lei das malhas de Kirchhoff a um circuito em série com bateria $\mathcal{E}$, resistor $R$ e capacitor $C$ fechado em $t = 0$:
$$\mathcal{E} - I R - \frac{q}{C} = 0.$$
Substitua $I = dq/dt$ e reorganize na forma linear de primeira ordem padrão:
$$\frac{dq}{dt} + \frac{1}{RC}q = \frac{\mathcal{E}}{R}.$$
Separando as variáveis (ou multiplicando pelo fator integrante $e^{t/(RC)}$) com a condição inicial $q(0) = 0$, obtém-se
$$\int_0^q \frac{dq'}{C\mathcal{E} - q'} = \int_0^t \frac{dt'}{RC} \implies -\ln\left(1 - \frac{q}{C\mathcal{E}}\right) = \frac{t}{RC} \implies q(t) = C\mathcal{E}\bigl(1 - e^{-t/(RC)}\bigr).$$
Derivando, obtém-se $I(t) = (\mathcal{E}/R)e^{-t/(RC)}$, e integrando a potência dissipada no resistor $\int_0^\infty I(t)^2 R\,dt = \frac{\mathcal{E}^2}{R}\int_0^\infty e^{-2t/(RC)}\,dt = \frac{1}{2}C\mathcal{E}^2$ comprova a divisão exata de energia 50/50.

## Exemplo resolvido

Um capacitor de $25\,\mu\text{F}$ inicialmente carregado a $V_0 = 40\text{ V}$ descarrega através de um resistor de $8,0\text{ k}\Omega$. Determine a constante de tempo $\tau$, a tensão do capacitor em $t = 0,20\text{ s}$ e a meia-vida $t_{1/2}$.

1. Constante de tempo:
$$\tau = R C = (8,0 \times 10^3\,\Omega)(25 \times 10^{-6}\text{ F}) = 0,20\text{ s}.$$
2. Tensão em $t = 0,20\text{ s} = 1,0\,\tau$:
$$V_C(0,20\text{ s}) = 40 e^{-1} \approx 40(0,3679) = 14,72\text{ V}.$$
3. Meia-vida:
$$t_{1/2} = \tau \ln 2 = (0,20\text{ s})(0,69315) \approx 0,139\text{ s}.$$
Verificação de unidades: $\Omega\cdot\text{F} = \text{s}$; o expoente $-t/\tau$ é adimensional, então $V_C$ permanece em volts.

## Casos limites e validade

- **Limite de tempo curto ($t \ll \tau$):** Expandindo $e^{-t/\tau} \approx 1 - t/\tau$, obtém-se crescimento linear da tensão $V_C(t) \approx (\mathcal{E}/\tau)t$ com corrente praticamente constante $\mathcal{E}/R$.
- **Limite de tempo longo ($t \gg \tau$):** Os transientes exponenciais decaem abaixo de $1\%$ após $t \approx 4,6\,\tau$, restando o regime permanente CC ($I \to 0$, o capacitor age como circuito aberto).
- **Idealização de resistência nula ($R \to 0$):** Fazer $R \to 0$ preveria corrente inicial infinita; na realidade, a indutância da fiação e a radiação impedem a carga instantânea, embora a energia total perdida permaneça $\frac{1}{2}C\mathcal{E}^2$.

### Erro comum

Usar a fórmula de decaimento da descarga $V_0 e^{-t/\tau}$ para um capacitor em carga em vez de $\mathcal{E}(1 - e^{-t/\tau})$, ou supor que reduzir a resistência $R$ pela metade corta pela metade o calor total dissipado durante a carga (isso dobra a potência de pico e reduz a duração pela metade, deixando o calor total dissipado inalterado em $\frac{1}{2}C\mathcal{E}^2$).

## Conceitos relacionados

Esta aula se apoia em Capacitância e associações de capacitores, leis dos nós e das malhas de Kirchhoff e EDOs lineares de primeira ordem. Ela fornece a base para a resposta transiente e amortecimento em RLC e para as equações de cabo de membrana e a dinâmica de Hodgkin-Huxley.
