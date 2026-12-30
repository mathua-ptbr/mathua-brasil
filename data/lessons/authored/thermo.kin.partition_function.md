# Função de partição canônica e energia livre

O denominador de normalização $Z = \sum_i e^{-\beta E_i}$ na distribuição de Boltzmann parece mera contabilidade, mas é a função geradora mestra da mecânica estatística de equilíbrio. Uma vez conhecido $Z(T, V, N)$, a energia livre de Helmholtz segue imediatamente de $F = -k_B T \ln Z$ e todo observável macroscópico — energia interna, entropia, pressão e capacidade térmica — resulta de simples derivação, sem nunca mais somar probabilidades explicitamente.

## Função de partição canônica Z e energia livre de Helmholtz

Somar os pesos de Boltzmann sobre todos os microestados (ou níveis de energia com degenerescência $g_i$) fornece a **função de partição canônica** e a **energia livre de Helmholtz**:
$$Z(T, V, N) = \sum_{\text{estados } i} e^{-\beta E_i} = \sum_{\text{níveis } n} g_n e^{-\beta E_n}, \qquad F = -k_B T \ln Z.$$

## Energia média e entropia a partir das derivadas de ln Z

Derivar $\ln Z$ em relação a $\beta = 1/(k_B T)$ ou a $V$ fornece médias termodinâmicas exatas:
$$U = \langle E \rangle = -\left(\frac{\partial \ln Z}{\partial \beta}\right)_{V,N} = k_B T^2 \left(\frac{\partial \ln Z}{\partial T}\right)_{V,N},$$
$$P = k_B T \left(\frac{\partial \ln Z}{\partial V}\right)_{T,N}, \qquad S = -\left(\frac{\partial F}{\partial T}\right)_{V,N} = \frac{U - F}{T} = k_B \ln Z + \frac{U}{T}.$$

## Fatoração de Z para subsistemas independentes

Se um hamiltoniano composto se decompõe em partes que não interagem $H = H_A + H_B$, sua função de partição se fatora:
$$Z_{AB} = Z_A Z_B \implies F_{AB} = F_A + F_B, \quad U_{AB} = U_A + U_B.$$
Para $N$ unidades distinguíveis que não interagem, $Z_N = Z_1^N$; para $N$ partículas clássicas diluídas indistinguíveis, $Z_N = Z_1^N / N!$.

## Definição

A **função de partição canônica** $Z(T, V, N)$ é adimensional; a **energia livre de Helmholtz** $F = -k_B T \ln Z$ e a **energia média** $U$ têm unidades do SI $\text{J}$; a **entropia** $S$ tem unidades $\text{J/K}$. Valem as convenções de sinal padrão $dF = -S\,dT - P\,dV + \mu\,dN$.

## Dedução

Derive $\ln Z = \ln \sum_i e^{-\beta E_i}$ em relação a $\beta$:
$$-\frac{\partial \ln Z}{\partial \beta} = -\frac{1}{Z}\sum_i (-E_i)e^{-\beta E_i} = \sum_i E_i P_i = \langle E \rangle = U.$$
Em seguida, calcule a entropia de Gibbs-Shannon $S = -k_B \sum_i P_i \ln P_i$ usando $\ln P_i = -\beta E_i - \ln Z$:
$$S = -k_B \sum_i P_i (-\beta E_i - \ln Z) = k_B \beta \sum_i P_i E_i + k_B \ln Z = \frac{U}{T} + k_B \ln Z.$$
Reorganizando, obtém-se $U - TS = -k_B T \ln Z$, estabelecendo a identidade-ponte $F = -k_B T \ln Z$.

## Exemplo resolvido

Um único oscilador harmônico quântico tem níveis de energia $E_n = (n + \frac{1}{2})\hbar\omega$ ($n = 0, 1, 2, \dots$). Calcule $Z$ e $U$ quando $\beta \hbar \omega = \ln 3$.

Somando a série geométrica, obtém-se
$$Z = \sum_{n=0}^\infty e^{-\beta \hbar\omega (n + 1/2)} = \frac{e^{-\beta\hbar\omega/2}}{1 - e^{-\beta\hbar\omega}}.$$
Com $x = e^{-\beta\hbar\omega} = e^{-\ln 3} = 1/3$ e $x^{1/2} = 1/\sqrt{3}$:
$$Z = \frac{1/\sqrt{3}}{1 - 1/3} = \frac{3}{2\sqrt{3}} = \frac{\sqrt{3}}{2} \approx 0,866.$$
Derivando $\ln Z = -\frac{1}{2}\beta\hbar\omega - \ln(1 - e^{-\beta\hbar\omega})$, obtém-se
$$U = -\frac{\partial \ln Z}{\partial \beta} = \hbar\omega\left(\frac{1}{2} + \frac{1}{e^{\beta\hbar\omega} - 1}\right) = \hbar\omega\left(\frac{1}{2} + \frac{1}{3 - 1}\right) = 1,00\,\hbar\omega.$$
Verificação dimensional: $Z$ é adimensional e $U$ tem unidades de energia de $\hbar\omega$.

## Casos limites e validade

Quando $T \to 0$ ($\beta \to \infty$), $Z \approx g_0 e^{-\beta E_0}$, logo $F \to E_0 - k_B T \ln g_0$ e $U \to E_0$ (para o oscilador, energia de ponto zero $\frac{1}{2}\hbar\omega$). Quando $T \to \infty$ ($\beta\hbar\omega \ll 1$), $e^{\beta\hbar\omega} - 1 \approx \beta\hbar\omega$, logo $U \to k_B T$, recuperando a equipartição clássica! A fatoração $Z_{AB} = Z_A Z_B$ deixa de valer sempre que termos de interação acoplam os subsistemas $A$ e $B$.

### Erro comum

Aplicar $Z_N = Z_1^N$ sem dividir por $N!$ para moléculas de gás indistinguíveis produz entropia não extensiva (o paradoxo de Gibbs). Apenas sítios de rede distinguíveis ou osciladores localizados obedecem $Z_N = Z_1^N$ sem o $1/N!$.

## Conceitos relacionados

Esta aula se apoia em Conjunto canônico e pesos de Boltzmann. Ela dá suporte direto a Flutuações de energia e capacidade térmica em conjuntos canônicos, Conjunto grande canônico e potencial grande canônico, Função de partição do gás ideal clássico e paradoxo de Gibbs, Teorema da equipartição e sua falha quântica e Existência do limite termodinâmico para a energia livre.
