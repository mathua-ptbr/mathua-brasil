# Ligação de Feynman-Kac entre EDPs e esperanças

O teorema de Feynman-Kac conecta uma equação diferencial parcial parabólica com a esperança de um funcional de um processo estocástico. Em finanças, ele explica por que resolver a EDP de Black-Scholes é equivalente a tomar uma esperança descontada neutra ao risco do pagamento terminal e por que títulos de cupom zero e opções digitais podem ser calculados diretamente como esperanças.

## Ligação de Feynman-Kac entre EDPs e esperanças: definição e hipóteses

Seja $X_t$ seguindo uma difusão de Markov $dX_t=\mu(t,X_t)\,dt+\sigma(t,X_t)\,dW_t$ e seja $r(t,X_t)$ uma taxa de desconto. Suponha que $u(t,x)$ seja uma solução suficientemente suave da EDP parabólica regressiva
$$\frac{\partial u}{\partial t}+\mu(t,x)\frac{\partial u}{\partial x}+\frac{1}{2}\sigma^2(t,x)\frac{\partial^2 u}{\partial x^2}-r(t,x)u=0$$
com condição terminal $u(T,x)=g(x)$ e condições de crescimento ou de fronteira apropriadas. Então a representação de Feynman-Kac é
$$u(t,x)=E\left[\left.\exp\left(-\int_t^T r(s,X_s)\,ds\right)g(X_T)\right|X_t=x\right].$$
Para taxa de desconto constante $r$ e movimento browniano geométrico neutro ao risco $dS=(r-q)S\,dt+\sigma S\,dW^{\mathbb{Q}}$, a EDP de Black-Scholes é um caso particular com $g(S)=\max(S-K,0)$ para uma opção de compra. Um título de cupom zero que paga $F$ no vencimento $T$ tem preço $F e^{-r(T-t)}$ sem dependência do processo da ação. Uma opção digital do tipo tudo ou nada (cash-or-nothing) de compra que paga um real se $S_T>K$ tem preço $e^{-rT}\mathbb{Q}(S_T>K)=e^{-rT}N(d_2)$. O teorema supõe coeficientes mensuráveis, integrabilidade e regularidade adequadas para uma solução única, e condições terminal e de fronteira compatíveis com o pagamento. Quando a taxa de desconto é zero, a EDP não tem o termo $-ru$ e a representação é uma esperança pura; em geral, o fator de desconto dentro da esperança deve usar o mesmo processo de taxa curta que aparece na EDP.

## Ligação de Feynman-Kac entre EDPs e esperanças: dedução e fórmulas centrais

Aplique a fórmula de Itô ao processo descontado $Y_t=e^{-\int_0^t r(s,X_s)ds}u(t,X_t)$. Sua diferencial é
$$dY_t=e^{-\int_0^t r ds}\left(u_t+\mu u_x+\frac{1}{2}\sigma^2 u_{xx}-ru\right)dt+e^{-\int_0^t r ds}\sigma u_x\,dW_t.$$
O coeficiente de deriva (drift) se anula pela EDP, então, sob integrabilidade, $Y_t$ é um martingal local e, com limitação ou localização, um martingal. Portanto $Y_t=E[Y_T\mid\mathcal{F}_t]$, e substituindo $Y_T=e^{-\int_0^T r ds}g(X_T)$ obtém-se a fórmula de Feynman-Kac. Para a opção de compra de Black-Scholes, a esperança é a mesma integral neutra ao risco que leva a $SN(d_1)-Ke^{-rT}N(d_2)$; para um título digital $g(S)=\mathbf{1}_{S_T>K}$, a esperança se reduz à probabilidade de exercício $N(d_2)$ multiplicada pelo fator de desconto. Para o logaritmo esperado do preço, a linearidade da esperança e a distribuição normal do log-retorno dão $E^{\mathbb{Q}}[\ln S_T]=\ln S_0+(r-q-\frac{1}{2}\sigma^2)T$, que também resolve a EDP linear degenerada correspondente. A representação deixa claro que a deriva da EDP e a deriva da esperança devem coincidir: usar a deriva física $\mu$ na EDE enquanto se mantém o desconto neutro ao risco na EDP precificaria o processo errado.

## Ligação de Feynman-Kac entre EDPs e esperanças: exemplo resolvido e casos de fronteira

Tome $S=100$, $K=100$, $r=5$ por cento, $\sigma=20$ por cento, $q=0$ e $T=1$ ano. A probabilidade neutra ao risco de terminar acima do preço de exercício é $N(d_2)$ com
$$d_2=\frac{\ln(100/100)+(0.05-0.5(0.20)^2)}{0.20}=\frac{0.03}{0.20}=0.15,$$
então $N(d_2)\approx 0.5596$. O preço da opção digital de compra do tipo tudo ou nada é
$$e^{-0.05}N(0.15)=0.5323\text{ reais}.$$
Um título de cupom zero que paga 100 reais em um ano tem preço
$$100e^{-0.05}=95.12\text{ reais}.$$
O logaritmo esperado neutro ao risco do preço da ação é $\ln 100+(0.05-0.02)=4.6352$. Na fronteira $r=0$ os fatores de desconto são iguais a um e o preço digital é igual a $N(d_2)$; quando o pagamento é constante $g(S)=100$, a esperança é determinística e se reduz ao preço do título de cupom zero $100e^{-r(T-t)}$ independente da volatilidade.

## Contraexemplo e armadilhas comuns

A afirmação de que Feynman-Kac liga uma EDP a uma esperança não descontada mesmo quando a EDP contém um termo de taxa de desconto é falsa. Para o título digital acima, a esperança descontada é $e^{-0.05}N(0.15)\approx 0.5323$ reais, enquanto omitir o fator de desconto dá $N(0.15)\approx 0.5596$ reais. A EDP para o preço digital tem um termo $-ru$ cujo efeito é precisamente multiplicar a esperança por $e^{-rT}$; descartá-lo corresponde a uma EDP diferente com taxa de desconto zero e viola a ausência de arbitragem, pois receber um real no vencimento vale menos do que um real hoje. Ambos os números usam o mesmo $d_2$ e a mesma probabilidade normal, de modo que a comparação isola o termo da taxa de desconto.

### Erro comum

Um erro comum é misturar a deriva física no processo estocástico com a deriva neutra ao risco exigida pela EDP de precificação, ou esquecer o fator de desconto na esperança enquanto se mantém o termo $-ru$ na EDP. Outro erro é aplicar a representação sem verificar as condições de fronteira e de crescimento, o que pode produzir esperanças divergentes para pagamentos que crescem mais rápido do que o processo permite. Para um pagamento constante, a volatilidade da ação se cancela e o preço é um fator de desconto determinístico; confundir esse caso degenerado com uma fórmula geral que ignora a volatilidade nos pagamentos de opções leva a preços de opções de compra incorretos.

## Conceitos relacionados

Esta aula se apoia no movimento browniano geométrico, na EDP de Black-Scholes e no teorema de Girsanov. Ela fundamenta a precificação de opções neutra ao risco, a precificação de títulos de cupom zero em modelos de taxa curta, a precificação de títulos digitais e com barreira e o estimador de Monte Carlo cuja esperança é justificada pela representação de Feynman-Kac.
