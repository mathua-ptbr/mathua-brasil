# Identidade termodinâmica fundamental

Combinar a primeira lei e a segunda lei em uma única equação diferencial elimina completamente as quantidades dependentes do caminho $\delta Q$ e $\delta W$, deixando apenas uma relação pura entre funções de estado. A identidade termodinâmica fundamental resultante $dU = T\,dS - P\,dV + \mu\,dN$ codifica toda a termodinâmica de equilíbrio de uma substância simples em uma única superfície $U(S, V, N)$ cujas inclinações fornecem temperatura, pressão e potencial químico.

## Variação diferencial de energia a partir de T dS - P dV

Para um sistema fechado simples compressível com número de partículas fixo, a identidade fundamental se escreve
$$dU = T\,dS - P\,dV.$$
Embora seja deduzida usando as substituições reversíveis $\delta Q_{\text{rev}} = T\,dS$ e $\delta W_{\text{rev}} = P\,dV$, toda variável em $dU = T\,dS - P\,dV$ é uma função de estado, de modo que a relação diferencial vale entre *quaisquer* dois estados de equilíbrio vizinhos, independentemente de o caminho real entre eles ser reversível ou irreversível.

## Derivadas parciais para temperatura e pressão

Encarrar a energia interna como função de suas variáveis naturais $U = U(S, V)$ identifica os conjugados intensivos diretamente como derivadas parciais:
$$T = \left(\frac{\partial U}{\partial S}\right)_V, \qquad P = -\left(\frac{\partial U}{\partial V}\right)_S.$$
Reorganizando para $dS = \frac{1}{T}dU + \frac{P}{T}dV$ obtém-se a representação equivalente em entropia:
$$\frac{1}{T} = \left(\frac{\partial S}{\partial U}\right)_V, \qquad \frac{P}{T} = \left(\frac{\partial S}{\partial V}\right)_U.$$

## Combinando a primeira e a segunda leis para sistemas abertos

Quando o número de partículas $N$ (ou o número de mols $n$) pode variar, acrescentar o trabalho químico fornece a relação fundamental completa
$$dU = T\,dS - P\,dV + \mu\,dN, \qquad \mu = \left(\frac{\partial U}{\partial N}\right)_{S,V} = -T\left(\frac{\partial S}{\partial N}\right)_{U,V}.$$

## Definição

A **identidade termodinâmica fundamental** é $dU = T\,dS - P\,dV + \mu\,dN$, em que $U$ ($\text{J}$), $S$ ($\text{J/K}$), $V$ ($\text{m}^3$) e $N$ (contagem adimensional ou mols) são variáveis de estado extensivas, enquanto $T$ ($\text{K}$), $P$ ($\text{Pa}$) e $\mu$ ($\text{J}$ por partícula ou $\text{J/mol}$) são conjugados intensivos. Convenção de sinais: $dU = \delta Q - \delta W$ com $\delta W = P\,dV$.

## Dedução

Para um processo reversível infinitesimal de um sistema hidrostático fechado, a primeira lei afirma $dU = \delta Q_{\text{rev}} - \delta W_{\text{rev}}$. Pelo teorema de Clausius, $\delta Q_{\text{rev}} = T\,dS$ e, para trabalho quase estático de fronteira mecânica, $\delta W_{\text{rev}} = P\,dV$. Substituindo ambos, obtém-se $dU = T\,dS - P\,dV$. Como $U$, $S$ e $V$ são funções de estado, a diferencial exata de $U(S, V)$ é $dU = (\partial U/\partial S)_V\,dS + (\partial U/\partial V)_S\,dV$. Comparando os coeficientes termo a termo, estabelece-se $T = (\partial U/\partial S)_V$ e $-P = (\partial U/\partial V)_S$. Incluir a troca de partículas acrescenta $(\partial U/\partial N)_{S,V}\,dN \equiv \mu\,dN$.

## Exemplo resolvido

Um gás ideal monoatômico satisfaz a relação fundamental da entropia $S(U, V) = n C_V \ln(U/U_0) + n R \ln(V/V_0) + S_0$ com $C_V = \frac{3}{2}R$. Use as derivadas parciais de $S(U, V)$ para recuperar $U(T)$ e $PV = nRT$ e calcule $\Delta U$ para uma pequena variação $\Delta S = 4.0\text{ J/K}$ e $\Delta V = 0.005\text{ m}^3$ em torno de $T = 350\text{ K}$ e $P = 120\text{ kPa}$.

Derivando $S(U, V)$, obtém-se
$$\frac{1}{T} = \left(\frac{\partial S}{\partial U}\right)_V = \frac{n C_V}{U} \implies U = n C_V T = \frac{3}{2}nRT,$$
$$\frac{P}{T} = \left(\frac{\partial S}{\partial V}\right)_U = \frac{nR}{V} \implies PV = nRT.$$
Para a pequena variação de estado:
$$\Delta U \approx T\Delta S - P\Delta V = (350\text{ K})(4.0\text{ J/K}) - (1.20 \times 10^5\text{ Pa})(0.005\text{ m}^3) = 1400\text{ J} - 600\text{ J} = 800\text{ J}.$$
Verificação dimensional: $\text{K}\cdot(\text{J/K}) = \text{J}$ e $\text{Pa}\cdot\text{m}^3 = \text{J}$.

## Casos limites e validade

Com entropia constante ($dS = 0$, adiabático reversível), $dU = -P\,dV$, recuperando o trabalho mecânico a partir da energia interna. Com volume constante ($dV = 0$, sistema fechado), $dU = T\,dS$, correspondendo ao aquecimento isocórico. Se existirem modos adicionais de trabalho — como magnetização magnética ($B\,dM$), tensão superficial ($\gamma\,dA$) ou polarização elétrica ($\mathbf{E}\cdot d\mathbf{p}$) — os pares conjugados correspondentes devem ser acrescentados a $dU$.

### Erro comum

Supor que $dU = T\,dS - P\,dV$ falha para processos irreversíveis confunde $\delta Q$ com $T\,dS$ e $\delta W$ com $P\,dV$. Em um passo irreversível $\delta Q < T\,dS$ e $\delta W < P\,dV$, mas os termos excedentes se cancelam identicamente, de modo que $dU = \delta Q - \delta W = T\,dS - P\,dV$ permanece exata entre estados de equilíbrio.

## Conceitos relacionados

Esta aula se apoia em Desigualdade de Clausius e entropia termodinâmica e Calor, energia interna e a primeira lei. Ela é a ponte central para os princípios de Máxima entropia e mínima energia e Energia livre de Helmholtz e equilíbrio a T constante.
