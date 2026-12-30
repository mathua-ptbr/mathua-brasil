# Crescimento populacional exponencial e tempo de duplicação

Uma população fechada cuja taxa de natalidade per capita excede sua taxa de mortalidade per capita por uma fração constante cresce ou decai exponencialmente. O tempo de duplicação depende apenas da taxa líquida per capita e é independente do tamanho inicial da população. Esta aula trata da lei exponencial contínua, sua contraparte geométrica discreta e a relação entre taxa líquida de crescimento, meia-vida e tempo de duplicação.

## Hipóteses do modelo

O modelo contínuo assume uma população fechada, sem migração, recursos ilimitados, sem dependência da densidade e uma taxa per capita constante $r = b - d$ em unidades de tempo inverso. $N(t)$ é o tamanho da população no instante $t \ge 0$ e $N_0 > 0$ é o tamanho inicial. O modelo discreto assume que as gerações não se sobrepõem e que cada geração multiplica a população pelo mesmo fator $1 + r$.

## Lei exponencial contínua e tempo de duplicação

Com taxa per capita constante $r$, a equação de balanço é $\frac{dN}{dt} = rN$ com $N(0)=N_0$. A separação de variáveis dá $\int_{N_0}^{N} \frac{dN}{N} = \int_0^t r\,dt$, logo $N(t)=N_0 e^{rt}$. Se $r>0$ a população cresce sem limite; se $r<0$ ela decai em direção a zero; se $r=0$ ela permanece em $N_0$. O tempo de duplicação resolve $N(t_d)=2N_0$, então $e^{rt_d}=2$ e $t_d = \ln 2 / r$ para $r>0$. O tamanho inicial se cancela, portanto toda população em crescimento exponencial com o mesmo $r$ tem o mesmo tempo de duplicação.

## Crescimento geométrico discreto

Quando as gerações são discretas e a população se multiplica por $\lambda = 1+R$ a cada geração, a recorrência é $N_{t+1} = \lambda N_t$ com $N_0$ dado. Iterando, obtém-se $N_t = N_0 \lambda^t$ para $t \ge 0$ inteiro. Aqui $R$ é o aumento proporcional por geração e $\lambda$ é a taxa finita de aumento. Se $\lambda>1$ a população cresce geometricamente; se $0<\lambda<1$ ela decresce até zero. Comparar $\lambda^t$ com $e^{rt}$ mostra que a taxa contínua per capita correspondente a um fator discreto $\lambda$ é $r=\ln \lambda$, e não $\lambda-1$.

## Dedução

### Taxa líquida de crescimento e meia-vida

Para um decaimento exponencial com taxa $r<0$, escreva $a=-r>0$. A meia-vida $t_{1/2}$ resolve $N(t_{1/2})=N_0/2$, então $e^{-a t_{1/2}}=1/2$ e $t_{1/2}=\ln 2 / a = \ln 2/(-r)$. O tempo de duplicação e a meia-vida compartilham o numerador $\ln 2$ e diferem apenas pelo valor absoluto da taxa. Uma verificação útil é a regra de bolso da duplicação: uma taxa de $r=0.07$ por unidade de tempo dá $t_d \approx 10$ unidades de tempo, pois $0.693/0.07 \approx 9.9$. A taxa per capita é uma grandeza intensiva, enquanto os totais de nascimentos e mortes são extensivos e escalam com $N$.

## Exemplo resolvido

Em uma cultura de bactérias com $N_0=200$ células e taxa líquida per capita $r=0.05$ por hora, a população após $t=10$ horas é $N(10)=200e^{0.05\cdot 10}=200e^{0.5}\approx 329.74$ células. O tempo de duplicação é $t_d=\ln 2/0.05\approx 13.86$ horas. No modelo discreto com um aumento de 10 por cento por geração, $N_0=200$ e $t=3$ gerações dão $N_3=200(1.10)^3=200(1.331)=266.2$ células. Ambos os modelos concordam qualitativamente sobre o crescimento, mas diferem quantitativamente porque $\ln(1.10)\approx 0.0953$ não é igual a 0.10.

## Contraexemplo e limitações

Se uma população cresce exponencialmente a 5 por cento por hora, uma previsão de crescimento de 50 por cento em 10 horas está errada, pois a capitalização composta dá $e^{0.5}-1\approx 64.87$ por cento. A fórmula também falha quando os recursos se tornam limitantes ou quando as taxas per capita dependem da densidade. Aplicar $t_d=\ln 2/r$ a uma população logística em sua capacidade de suporte dá um número finito mesmo que o crescimento tenha parado; a lei exponencial exige $r$ constante e ausência de capacidade de suporte.

### Erro comum

Um erro frequente é usar a taxa percentual $R$ diretamente em $e^{Rt}$ após converter um fator discreto incorretamente, por exemplo escrevendo $e^{0.10t}$ quando a taxa contínua verdadeira é $\ln(1.10)\approx 0.0953$. Outro erro é dividir pelo tamanho inicial da população ao calcular um tempo de duplicação, mas $N_0$ se cancela em $e^{rt}=2$. Sempre declare se a taxa é por unidade de tempo em tempo contínuo ou um multiplicador por geração.

## Conceitos relacionados

Esta aula se apoia em equações diferenciais separáveis de primeira ordem. Ela fornece a base para o crescimento logístico, as matrizes de Leslie estruturadas por idade e a dinâmica predador-presa de Lotka-Volterra.
