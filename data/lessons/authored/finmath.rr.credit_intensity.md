# Modelos de intensidade de forma reduzida e credit default swaps

Os modelos de crédito de forma reduzida tratam o default como um tempo de parada imprevisível com uma intensidade ou taxa de risco, em vez de derivar o default do valor do balanço patrimonial da empresa. A probabilidade de sobrevivência é a exponencial da intensidade integrada, e os credit default swaps transferem o risco de default em troca de um spread de prêmio periódico. A abordagem é tratável para precificar instrumentos sensíveis ao crédito e calibrar com cotações de CDS de mercado.

## Modelos de intensidade de forma reduzida e credit default swaps: definição e hipóteses

Seja $\tau>0$ o tempo aleatório de default de um emissor de crédito e seja $\lambda_t\ge0$ sua intensidade de default adaptada ou taxa de risco. Condicional à sobrevivência até o tempo $t$, a probabilidade instantânea de default em um pequeno intervalo $[t,t+dt]$ é
$$\mathbb{P}(\tau\in(t,t+dt]\mid\tau>t)=\lambda_t\,dt.$$
A probabilidade de sobrevivência de 0 a $t$ é, portanto, $S(t)=\exp(-\int_0^t\lambda_s\,ds)$, e para intensidade constante $\lambda>0$ isso se torna $S(t)=e^{-\lambda t}$ com densidade de default $f(t)=\lambda e^{-\lambda t}$. Em um credit default swap, o comprador de proteção paga um spread periódico $s$ sobre o valor nominal $N$ até o default ou o vencimento $T$, e o vendedor de proteção paga $N(1-R)$ no default, onde $R\in[0,1]$ é a taxa de recuperação. Ignorando o desconto e as aproximações de acúmulo, igualar os pagamentos esperados de prêmio e de proteção fornece o spread par aproximado
$$s\approx\lambda(1-R)$$
para intensidade constante e risco pequeno. Com desconto contínuo à taxa livre de risco $r$ e $\lambda,R$ constantes, o valor presente das perdas de crédito esperadas sobre o valor nominal $N$ em $[0,T]$ é
$$\int_0^T e^{-rt}N(1-R)\lambda e^{-\lambda t}\,dt
=N(1-R)\frac{\lambda}{r+\lambda}\left(1-e^{-(r+\lambda)T}\right).$$
As fórmulas assumem intensidade constante ou determinística, taxa de recuperação $R$ conhecida e paga no default, independência entre recuperação e momento do default ou expectativas condicionais apropriadas, ausência de risco de direção errada (wrong-way risk) e acúmulo contínuo de prêmio para a aproximação integral. Quando $\lambda=0$ o emissor nunca entra em default, a sobrevivência é um e os spreads são zero; quando $R=1$ não há perda dado o default e a proteção é sem valor. Quando $T\to\infty$ a integral de perda esperada converge para $N(1-R)\lambda/(r+\lambda)$ desde que $r+\lambda>0$.

## Modelos de intensidade de forma reduzida e credit default swaps: dedução e fórmulas centrais

Seja $S(t)=\mathbb{P}(\tau>t)$. Em um pequeno intervalo, a probabilidade condicional de default é $\lambda_t dt$, então $S(t+dt)=S(t)(1-\lambda_t dt+o(dt))$. Reorganizando, obtém-se $S'(t)=-\lambda_t S(t)$ com $S(0)=1$, cuja solução é $S(t)=\exp(-\int_0^t\lambda_s ds)$. Para $\lambda$ constante, a densidade de default é $-S'(t)=\lambda e^{-\lambda t}$. Um CDS par iguala a perna de prêmio, em que o comprador paga $sN$ nas datas de sobrevivência, à perna de proteção, em que o vendedor paga $N(1-R)$ no default. Na aproximação contínua mais simples, sem desconto e com acúmulo contínuo de prêmio, o valor da perna de prêmio até $T$ é $sN\int_0^T S(t)dt$ e o valor da perna de proteção é $N(1-R)\int_0^T f(t)dt=N(1-R)(1-S(T))$. Igualando-os, obtém-se $s=(1-R)(1-S(T))/\int_0^T S(t)dt$; para $\lambda T$ pequeno com $S(t)\approx1$, isso se reduz a $s\approx\lambda(1-R)$. Para o valor presente da perda esperada, use a função de sobrevivência dentro da esperança: a perda no tempo $t$ ocorre com densidade $f(t)=\lambda e^{-\lambda t}$ e é descontada a $e^{-rt}$, então
$$ELPV=\int_0^T e^{-rt}N(1-R)\lambda e^{-\lambda t}dt
=N(1-R)\frac{\lambda}{r+\lambda}\left(1-e^{-(r+\lambda)T}\right).$$
Esta é a integral da perda esperada descontada ao longo do horizonte. Na precificação de forma reduzida, a intensidade pode ser determinística ou estocástica, e a calibração com spreads de CDS observados resolve para $\lambda$ ou para uma curva de intensidade por partes, dadas as hipóteses de recuperação. O modelo não explica por que o default ocorre, diferentemente dos modelos estruturais de Merton; em vez disso, trata o default como um salto com intensidade condicional, permitindo cálculos tratáveis de sobrevivência e perda.

## Modelos de intensidade de forma reduzida e credit default swaps: exemplo resolvido e casos-limite

Suponha que um emissor de crédito tenha intensidade de default constante $\lambda=5$ por cento ao ano. Ao longo de $t=5$ anos, a probabilidade de sobrevivência é
$$S(5)=e^{-0,05\times 5}=e^{-0,25}=77,88\text{ por cento}.$$
Com taxa de recuperação $R=40$ por cento, o spread par aproximado do CDS é
$$s\approx\lambda(1-R)=0,05(1-0,40)=0,03,$$
ou 3,00 por cento ao ano. Para um título com valor nominal $N=1000$ dólares, recuperação de 40 por cento, intensidade de 5 por cento, taxa de desconto livre de risco de 3 por cento e horizonte $T=3$ anos, o valor presente esperado das perdas de crédito é
$$ELPV=1000(0,60)\frac{0,05}{0,03+0,05}\left(1-e^{-(0,03+0,05)3}\right)=80,01\text{ dólares}.$$
No limite $t=0$ a sobrevivência é 100 por cento; quando $t\to\infty$ com $\lambda>0$ a sobrevivência tende a zero; quando $\lambda=0$ a sobrevivência permanece em 100 por cento e o spread e a perda esperada são zero. Uma taxa de recuperação maior reduz a perda dado o default e diminui tanto o spread quanto a perda esperada em proporção direta.

## Contraexemplo e armadilhas comuns

A afirmação de que a probabilidade de default ao longo de um horizonte $t$ é igual a $\lambda t$ para $t$ grande é falsa, porque $\lambda t$ pode exceder um, enquanto uma probabilidade não pode. Com intensidade constante $\lambda=20$ por cento ao ano e horizonte $t=5$ anos, a aproximação linear fornece $\lambda t=1,0$, o que é impossível como probabilidade, enquanto a fórmula exponencial exata de sobrevivência fornece probabilidade de default
$$1-S(5)=1-e^{-0,20\times 5}=1-e^{-1}\approx 0,6321,$$
ou cerca de 63,21 por cento. O exemplo usa uma intensidade positiva válida e um horizonte válido, e mostra por que a sobrevivência deve usar a exponencial de menos a intensidade integrada, em vez de um atalho linear de primeira ordem, uma vez que $\lambda t$ não é pequeno.

### Erro comum

Um erro comum é tratar a intensidade $\lambda$ como a probabilidade de sobrevivência ou esquecer o fator de recuperação no spread do CDS, reportando $s=\lambda$ em vez de $\lambda(1-R)$. Outro erro é calcular o valor presente da perda esperada com probabilidades não descontadas ou usar uma densidade de default que ignora a sobrevivência quando a intensidade varia ao longo do tempo. Em modelos de forma reduzida, a intensidade é definida sob uma medida de precificação para avaliação e pode incluir um prêmio de risco em relação às frequências físicas de default, de modo que calibrar spreads de CDS exige a intensidade neutra ao risco e hipóteses consistentes de recuperação e contagem de dias. Para intensidades estocásticas, a sobrevivência é a esperança de $\exp(-\int\lambda_s ds)$, e não simplesmente a exponencial da intensidade integrada esperada.

## Conceitos relacionados

Esta aula se baseia no modelo de crédito estrutural de Merton, em funções de sobrevivência de probabilidade e no processo de Poisson. Ela leva à avaliação de CDS e notas vinculadas a crédito, ao bootstrapping da taxa de risco a partir de spreads de mercado, a modelos de default com intensidade estocástica e duplamente estocásticos e a extensões de risco de direção errada (wrong-way risk) para exposições de crédito de contraparte.
