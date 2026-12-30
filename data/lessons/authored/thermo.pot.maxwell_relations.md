# Relações de Maxwell da termodinâmica

A entropia não pode ser lida diretamente de um medidor como a pressão, o volume e a temperatura. As relações de Maxwell resolvem essa barreira experimental igualando derivadas parciais da entropia a derivadas $P$-$V$-$T$ diretamente mensuráveis. Elas surgem puramente da igualdade das derivadas parciais segundas mistas (teorema de Clairaut-Schwarz) aplicada aos quatro potenciais termodinâmicos $U$, $H$, $F$ e $G$, fornecendo uma álgebra sistemática para relacionar medições térmicas e mecânicas.

## Derivadas da entropia em relação à pressão e ao volume via relações de Maxwell

Aplicando $\partial^2 \Phi / (\partial x\,\partial y) = \partial^2 \Phi / (\partial y\,\partial x)$ a $dU = T\,dS - P\,dV$, $dH = T\,dS + V\,dP$, $dF = -S\,dT - P\,dV$ e $dG = -S\,dT + V\,dP$ obtêm-se as quatro **relações de Maxwell**:
$$\left(\frac{\partial T}{\partial V}\right)_S = -\left(\frac{\partial P}{\partial S}\right)_V, \qquad \left(\frac{\partial T}{\partial P}\right)_S = \left(\frac{\partial V}{\partial S}\right)_P,$$
$$\left(\frac{\partial S}{\partial V}\right)_T = \left(\frac{\partial P}{\partial T}\right)_V, \qquad \left(\frac{\partial S}{\partial P}\right)_T = -\left(\frac{\partial V}{\partial T}\right)_P.$$

## Derivada da energia interna em relação ao volume e equação de estado termodinâmica

Combinando $dU = T\,dS - P\,dV$ com a relação de Maxwell de Helmholtz $(\partial S/\partial V)_T = (\partial P/\partial T)_V$ obtém-se a **equação de estado termodinâmica**:
$$\left(\frac{\partial U}{\partial V}\right)_T = T\left(\frac{\partial P}{\partial T}\right)_V - P.$$
Para um gás ideal, $T(nR/V) - P = 0$, provando rigorosamente que $U$ é independente de $V$. Para um gás de van der Waals, $T\frac{nR}{V-nb} - P = a\frac{n^2}{V^2} > 0$, capturando diretamente a energia de atração coesiva.

## Variação isotérmica de entropia de gases reais e ideais

A relação de Maxwell de Gibbs expressa a variação isotérmica de entropia sob pressão usando o coeficiente de expansão térmica volumétrica $\alpha = \frac{1}{V}(\partial V/\partial T)_P$:
$$\left(\frac{\partial S}{\partial P}\right)_T = -\alpha V \implies \Delta S_T \approx -\alpha V\,\Delta P$$
para um sólido ou líquido incompressível. De modo análogo, integrando $(\partial S/\partial V)_T = nR/(V - nb)$ obtém-se $\Delta S_T = nR\ln[(V_2 - nb)/(V_1 - nb)]$ para um gás de van der Waals.

## Definição

As **relações de Maxwell** são identidades exatas entre derivadas parciais primeiras de $(T, S, P, V)$ válidas para qualquer sistema em equilíbrio de fase única com potenciais termodinâmicos suaves. Aqui $\alpha = \frac{1}{V}(\partial V/\partial T)_P$ tem unidades SI $\text{K}^{-1}$, $(\partial S/\partial V)_T$ tem unidades $\text{J/(K}\cdot\text{m}^3) = \text{Pa/K}$ e $(\partial U/\partial V)_T$ tem unidades $\text{J/m}^3 = \text{Pa}$.

## Dedução

Comece com a diferencial de Helmholtz $dF = -S\,dT - P\,dV$, em que $S = -(\partial F/\partial T)_V$ e $P = -(\partial F/\partial V)_T$. Como $F(T, V)$ é uma função de estado duas vezes continuamente diferenciável longe de transições de fase, o teorema de Clairaut garante
$$\frac{\partial^2 F}{\partial V\,\partial T} = \frac{\partial^2 F}{\partial T\,\partial V} \implies \left(\frac{\partial (-S)}{\partial V}\right)_T = \left(\frac{\partial (-P)}{\partial T}\right)_V \implies \left(\frac{\partial S}{\partial V}\right)_T = \left(\frac{\partial P}{\partial T}\right)_V.$$
Agora divida $dU = T\,dS - P\,dV$ por $dV$ a $T$ constante e substitua essa relação:
$$\left(\frac{\partial U}{\partial V}\right)_T = T\left(\frac{\partial S}{\partial V}\right)_T - P = T\left(\frac{\partial P}{\partial T}\right)_V - P.$$
Repetindo o teorema de Clairaut em $dU$, $dH$ e $dG$ obtêm-se as três relações de Maxwell restantes.

## Exemplo resolvido

Um bloco de cobre de volume $V = 2,0 \times 10^{-3}\text{ m}^3$ a $T = 300\text{ K}$ tem expansividade volumétrica $\alpha = 5,0 \times 10^{-5}\text{ K}^{-1}$. Sua pressão é aumentada isotermicamente em $\Delta P = 1,0 \times 10^8\text{ Pa}$ ($100\text{ MPa}$). Use uma relação de Maxwell para calcular $\Delta S$ e o calor $Q$ absorvido pelo cobre.

Por $(\partial S/\partial P)_T = -(\partial V/\partial T)_P = -\alpha V$:
$$\Delta S \approx -\alpha V\,\Delta P = -(5,0 \times 10^{-5}\text{ K}^{-1})(2,0 \times 10^{-3}\text{ m}^3)(1,0 \times 10^8\text{ Pa}) = -10,0\text{ J/K}.$$
O calor reversível absorvido é
$$Q = T\Delta S = (300\text{ K})(-10,0\text{ J/K}) = -3000\text{ J},$$
ou seja, $3,0\text{ kJ}$ de calor devem sair do cobre para manter sua temperatura constante durante a compressão. Verificação dimensional: $\text{K}^{-1}\cdot\text{m}^3\cdot\text{Pa} = \text{J/K}$.

## Casos limites e validade

Para a água líquida entre $0^{\circ}\text{C}$ e $4^{\circ}\text{C}$, $\alpha < 0$, logo $(\partial S/\partial P)_T = -\alpha V > 0$: comprimir água fria isotermicamente na verdade *aumenta* sua entropia e absorve calor! Atravessando uma fronteira de fase de primeira ordem (como a ebulição), as derivadas primeiras $S$ e $V$ sofrem descontinuidades, de modo que as derivadas parciais segundas divergem e as relações de Maxwell não se aplicam através do salto (a equação de Clausius-Clapeyron governa a curva de coexistência em seu lugar).

### Erro comum

Omitir o sinal de menos em $(\partial S/\partial P)_T = -(\partial V/\partial T)_P$ prevê que comprimir um sólido normal ($\alpha > 0$) absorve calor em vez de liberá-lo. Sempre rededuzir o sinal diretamente de $dG = -S\,dT + V\,dP$ (sinais opostos em $S$ e $V$ produzem um sinal de menos).

## Conceitos relacionados

Esta aula se apoia em energia livre de Gibbs e equilíbrio a $T$ e $P$ constantes e no teorema de Clairaut-Schwarz sobre derivadas parciais mistas. Ela leva diretamente a Funções de resposta e identidades termodinâmicas.
