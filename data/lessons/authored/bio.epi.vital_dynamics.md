# SIR com nascimentos, mortes e ciclos endêmicos amortecidos

Adicionar nascimentos e mortes ao modelo SIR permite que um patógeno persista de forma endêmica em vez de se extinguir após uma única onda. A renovação demográfica repõe os suscetíveis, sustentando um equilíbrio endêmico positivo quando $R_0>1$. Próximo desse equilíbrio, o sistema se aproxima dele por meio de oscilações amortecidas cuja taxa de amortecimento depende da renovação demográfica e de $R_0$.

## Hipóteses do modelo

Estende-se o SIR para incluir nascimentos e mortes a uma taxa per capita igual $\mu>0$, de modo que o tamanho total da população $N$ permaneça constante. Os suscetíveis nascem em $S$ à taxa $\mu N$ e todas as classes morrem à taxa per capita $\mu$. As equações são $\dot S=\mu N-\beta SI/N-\mu S$, $\dot I=\beta SI/N-(\gamma+\mu)I$ e $\dot R=\gamma I-\mu R$ com $N=S+I+R$. A transmissão é $\beta SI/N$, a taxa de recuperação é $\gamma$ e a mortalidade induzida pela doença é ignorada. Todos os parâmetros são constantes.

## SIR com nascimentos e mortes

O sistema SIR demográfico é $\dot S=\mu N-\beta SI/N-\mu S$, $\dot I=\beta SI/N-(\gamma+\mu)I$ e $\dot R=\gamma I-\mu R$. A derivada total é $\dot S+\dot I+\dot R=\mu N-\mu(S+I+R)=0$, logo $N$ é constante. O número básico de reprodução torna-se $R_0=\frac{\beta}{\gamma+\mu}$ porque um indivíduo infeccioso deixa a classe infecciosa seja pela recuperação à taxa $\gamma$, seja pela morte à taxa $\mu$. No equilíbrio livre de doença $S=N$, $I=0$ e $R=0$, a classe infecciosa cresce se $\beta>\gamma+\mu$. A renovação demográfica introduz continuamente recém-nascidos suscetíveis, e é por isso que um estado endêmico pode existir.

## Dedução

### Equilíbrio endêmico com demografia

Faça $\dot I=0$ com $I>0$ para obter $S^*/N=1/R_0=(\gamma+\mu)/\beta$. Então $\dot S=0$ dá $\mu N-\beta S^* I^*/N-\mu S^*=0$, que se rearranja para $\beta (S^*/N) I^*=\mu(N-S^*)$. Substitua $S^*/N=1/R_0$ para obter a fração endêmica $i^*=I^*/N=\frac{\mu}{\beta}(R_0-1)$, de modo que a contagem é $I^*=N\frac{\mu}{\beta}(R_0-1)$. Usando $\beta=R_0(\gamma+\mu)$, isso também pode ser lido como $i^*=\frac{\mu}{R_0(\gamma+\mu)}(R_0-1)$. O equilíbrio endêmico existe para $R_0>1$ e tem $I^*>0$. A fração de removidos segue de $N=S^*+I^*+R^*$ e $\dot R=0$, dando $R^*=\frac{\gamma}{\mu}I^*$. Para $R_0\le 1$ o único equilíbrio não negativo tem $I=0$.

## Oscilações amortecidas e taxa de amortecimento

Linearize no equilíbrio endêmico. O jacobiano no subsistema $(S,I)$ tem traço $T=-\mu-\beta I^* - (\gamma+\mu)+\beta S^*/N$. Como $\beta S^*/N=\gamma+\mu$, o segundo termo se cancela e $T=-\mu-\beta I^*=-\mu-\mu(R_0-1)=-\mu R_0$. O determinante é positivo para $R_0>1$. Quando o discriminante é negativo, os autovalores são complexos conjugados com parte real $-\mu R_0/2$ e parte imaginária $\omega=\sqrt{D-(\mu R_0/2)^2}$. A taxa de amortecimento é $\frac{\mu R_0}{2}$, de modo que as oscilações decaem numa escala de tempo $2/(\mu R_0)$. Maior renovação demográfica ou maior $R_0$ amortecem epidemias recorrentes mais rapidamente. Quando $\mu\to 0$ a taxa de amortecimento se anula e o sistema se aproxima de ondas SIR conservativas, sem reposição de suscetíveis.

## Exemplo resolvido

Tome $\beta=0.5$ por dia, $\gamma=0.1$ por dia e $\mu=0.01$ por dia. Então $\gamma+\mu=0.11$ e $R_0=0.5/0.11\approx 4.545$. A fração endêmica de suscetíveis é $1/R_0=0.22$ e a fração endêmica de infecciosos é $I^*/N=\frac{\mu}{\beta}(R_0-1)=\frac{0.01}{0.5}(3.545)\approx 0.0709$, ou 7,09 por cento de infecciosos. A taxa de amortecimento é $\mu R_0/2=0.01\cdot 4.545/2\approx 0.0227$ por dia, correspondendo a uma escala de tempo de amortecimento de cerca de $1/0.0227\approx 44$ dias.

## Contraexemplo e limitações

O SIR simples com nascimentos e mortes iguais supõe que os recém-nascidos suscetíveis entram imediatamente e que a imunidade é vitalícia. Se a imunidade diminui, os indivíduos recuperados retornam a $S$ e podem gerar oscilações sustentadas ou um nível endêmico diferente. Se a mortalidade varia por classe, $R_0$ muda porque os indivíduos infecciosos saem mais rapidamente. Para $R_0\le 1$ não há equilíbrio endêmico positivo e usar $I^*=(\mu/\beta)(R_0-1)$ fornece um valor negativo que não é biologicamente significativo. Por fim, a fórmula de amortecimento supõe que os parâmetros estão no regime oscilatório; para alguns valores de parâmetros os autovalores são reais e a aproximação é monótona em vez de oscilatória.

### Erro comum

Os estudantes frequentemente calculam $R_0=\beta/\gamma$ e ignoram a remoção demográfica dos indivíduos infecciosos; o denominador correto é $\gamma+\mu$. Outro erro é pensar que a fração endêmica de infecciosos no equilíbrio é igual a $1-1/R_0$; essa é a relação da fração de suscetíveis menos um, não a fração de infecciosos, que depende de $\mu/\beta$. Por fim, podem esperar oscilações não amortecidas para sempre, mas com $\mu$ positivo a linearização tem parte real negativa e as oscilações decaem.

## Conceitos relacionados

Esta aula se baseia em SIR e R0. Ela leva à persistência endêmica, a epidemias recorrentes e à análise do plano de fase de oscilações amortecidas.
