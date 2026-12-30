# Fasores e impedância complexa em CA

Resolver circuitos de corrente alternada em regime senoidal permanente com equações diferenciais rapidamente se torna trabalhoso, porque resistores, indutores e capacitores deslocam a corrente em relação à tensão por fases diferentes. O método dos fasores converte o cálculo em álgebra complexa: toda tensão ou corrente senoidal na frequência angular $\omega$ é representada como a parte real de uma exponencial complexa girante $A e^{j\omega t}$ (ou $A e^{i\omega t}$). A diferenciação no tempo simplesmente multiplica por $j\omega$, substituindo cada componente passivo por uma impedância complexa $Z$ que obedece exatamente às mesmas regras de associação em série, em paralelo e da lei de Ohm que a resistência em CC — capturando simultaneamente tanto a atenuação de amplitude quanto a defasagem.

## Reatâncias indutiva e capacitiva

Na frequência angular de excitação senoidal $\omega = 2\pi f$, as impedâncias complexas de um resistor, um indutor e um capacitor ideais são
$$Z_R = R, \qquad Z_L = j\omega L = j X_L, \qquad Z_C = \frac{1}{j\omega C} = -j X_C,$$
em que a **reatância indutiva** real $X_L = \omega L$ cresce linearmente com a frequência e a **reatância capacitiva** real $X_C = 1/(\omega C)$ diminui inversamente com a frequência. Em um indutor, a tensão está adiantada $90^\circ$ em relação à corrente; em um capacitor, a tensão está atrasada $90^\circ$ em relação à corrente.

## Módulo da impedância e corrente eficaz em RLC série

Para um circuito $RLC$ em série excitado por uma tensão eficaz $V_{\text{rms}}$ na frequência angular $\omega$, as impedâncias se somam diretamente: $Z = R + j(X_L - X_C)$. Seu módulo e a corrente eficaz resultante são
$$|Z| = \sqrt{R^2 + (X_L - X_C)^2}, \qquad I_{\text{rms}} = \frac{V_{\text{rms}}}{|Z|}.$$
Na ressonância série ($\omega = \omega_0 = 1/\sqrt{LC}$), $X_L = X_C$, a parte imaginária se cancela identicamente, a impedância atinge seu mínimo $|Z| = R$ e a corrente atinge seu pico $V_{\text{rms}}/R$.

## Ângulo de fase e potência real média em CA

O ângulo de fase $\phi$ pelo qual a tensão da fonte está adiantada em relação à corrente satisfaz $\tan\phi = (X_L - X_C)/R$ e define o **fator de potência** $\cos\phi = R/|Z|$. Como indutores e capacitores ideais devolvem toda a energia armazenada a cada meio ciclo, apenas a parte resistiva dissipa potência média no tempo:
$$P_{\text{avg}} = V_{\text{rms}} I_{\text{rms}} \cos\phi = I_{\text{rms}}^2 R.$$

## Definição

Um fasor complexo $\tilde{V} = V_0 e^{j\phi_V}$ codifica uma senoide real $v(t) = \operatorname{Re}(\tilde{V} e^{j\omega t}) = V_0\cos(\omega t + \phi_V)$, com valor eficaz $V_{\text{rms}} = V_0/\sqrt{2}$. A impedância complexa $Z = \tilde{V}/\tilde{I} = R + j X$ tem unidade SI ohm ($\Omega$, dimensão $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-2}$), em que $R$ é a resistência e $X = X_L - X_C$ é a reatância resultante. Aqui $j^2 = -1$ (notação padrão de engenharia, idêntica a $i$ na física). O ângulo de fase $\phi > 0$ indica um circuito indutivo (tensão adiantada em relação à corrente); $\phi < 0$ indica um circuito capacitivo (corrente adiantada em relação à tensão).

## Dedução

Excita-se uma malha $RLC$ em série com tensão complexa $\tilde{V} e^{j\omega t}$ e busca-se uma corrente de regime permanente $\tilde{I} e^{j\omega t}$. Substituindo em $L\,di/dt + R i + \frac{1}{C}\int i\,dt = v(t)$, obtém-se $d/dt \to j\omega$ e $\int dt \to 1/(j\omega)$:
$$\left(j\omega L + R + \frac{1}{j\omega C}\right)\tilde{I} e^{j\omega t} = \tilde{V} e^{j\omega t}.$$
Usando $1/j = -j$, a impedância entre colchetes é $Z = R + j(\omega L - 1/(\omega C))$, logo $|\tilde{I}| = |\tilde{V}|/\sqrt{R^2 + (X_L - X_C)^2}$. A média temporal da potência instantânea $p(t) = V_0\cos(\omega t + \phi)\,I_0\cos(\omega t)$ ao longo de um período, usando $\cos A \cos B = \frac{1}{2}[\cos(A - B) + \cos(A + B)]$, elimina o termo em $2\omega t$ e fornece $P_{\text{avg}} = \frac{1}{2}V_0 I_0\cos\phi = V_{\text{rms}} I_{\text{rms}}\cos\phi$.

## Exemplo resolvido

Um circuito $RLC$ em série com $R = 30\,\Omega$, $L = 0.10\text{ H}$ e $C = 50\,\mu\text{F}$ é excitado por uma fonte de CA de $100\text{ V}$ (eficaz) em $\omega = 500\text{ rad/s}$. Determine $X_L$, $X_C$, $|Z|$, $I_{\text{rms}}$ e a potência média $P_{\text{avg}}$.

1. Reatâncias:
$$X_L = \omega L = (500)(0.10) = 50\,\Omega, \qquad X_C = \frac{1}{\omega C} = \frac{1}{(500)(50 \times 10^{-6})} = \frac{1}{0.025} = 40\,\Omega.$$
2. Reatância resultante $X = X_L - X_C = 50 - 40 = +10\,\Omega$; módulo da impedância:
$$|Z| = \sqrt{30^2 + 10^2} = \sqrt{1000} \approx 31.62\,\Omega.$$
3. Corrente eficaz: $I_{\text{rms}} = V_{\text{rms}}/|Z| = 100 / 31.623 \approx 3.16\text{ A}$.
4. Potência real média: $P_{\text{avg}} = I_{\text{rms}}^2 R = (100^2/1000)(30) = 10 \times 30 = 300\text{ W}$.
Verificação de unidades: $(\text{rad/s})\cdot\text{H} = \Omega$, $1/((\text{rad/s})\cdot\text{F}) = \Omega$ e $\text{A}^2\cdot\Omega = \text{W}$.

## Casos limites e validade

- **Limite de CC ($\omega \to 0$):** $X_L \to 0$ (o indutor se torna um curto-circuito) e $X_C \to \infty$ (o capacitor se torna um circuito aberto), bloqueando a corrente contínua.
- **Limite de alta frequência ($\omega \to \infty$):** $X_L \to \infty$ (o indutor bloqueia sinais de alta frequência) e $X_C \to 0$ (o capacitor os curto-circuita).
- **Regime linear permanente:** os fasores se aplicam apenas a circuitos lineares e invariantes no tempo, após os transientes de partida terem se dissipado, excitados em uma única frequência (sinais com múltiplas frequências exigem superposição de Fourier).

### Erro comum

Somar as impedâncias do resistor, do indutor e do capacitor algebricamente como $R + X_L + X_C$ em vez de combiná-las como componentes complexas ortogonais $\sqrt{R^2 + (X_L - X_C)^2}$. Outra armadilha é calcular a potência média em CA como $V_{\text{rms}} I_{\text{rms}}$ sem multiplicar pelo fator de potência $\cos\phi$.

## Conceitos relacionados

Esta aula se apoia na resposta transitória e amortecimento em RLC e na Forma exponencial dos números complexos (fórmula de Euler). Ela fornece a base para Indutância mútua e transformadores acoplados.
