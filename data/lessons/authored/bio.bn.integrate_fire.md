# Neurônios integradores com vazamento e taxa de disparo

O modelo integrador com vazamento idealiza um neurônio como um capacitor com vazamento que integra a corrente de entrada até que o potencial de membrana atinja um limiar, e então reinicia. Ele ignora a forma detalhada de um potencial de ação, mas prevê a taxa de disparo em função da entrada constante, da constante de tempo da membrana e do limiar. O modelo é amplamente utilizado em neurociência computacional porque é analiticamente tratável e captura o comportamento de integração e disparo.

## Hipóteses do modelo

Seja $V(t)$ o potencial de membrana em relação ao repouso e $V_{rest}=0$. A dinâmica sublimiar é $\tau\frac{dV}{dt}=-V+RI$ onde $\tau>0$ é a constante de tempo da membrana, $R$ a resistência de entrada e $I$ a corrente de entrada. Defina o estímulo $V_{in}=RI$. Quando $V$ atinge o limiar $V_{th}>0$ o neurônio emite um disparo e $V$ reinicia em 0, opcionalmente após um período refratário absoluto $t_{ref}\ge 0$ durante o qual não pode disparar. Com $I$ constante e $V_{in}>V_{th}$ o disparo é periódico; com $V_{in}\le V_{th}$ o neurônio nunca atinge o limiar. Nenhuma adaptação, ruído sináptico ou forma de onda do potencial de ação é incluída.

## Equação do integrador com vazamento

A equação da membrana é $\tau\frac{dV}{dt}=-(V-V_{rest})+RI$. Fazendo $V_{rest}=0$ obtém-se $\tau\frac{dV}{dt}=-V+V_{in}$ onde $V_{in}=RI$. Esta é uma EDO linear de primeira ordem com tempo de relaxação $\tau$. Se $V(0)=0$ e $V_{in}$ é constante, a solução é $V(t)=V_{in}(1-e^{-t/\tau})$. A tensão se aproxima de $V_{in}$ assintoticamente, de modo que um disparo só ocorre se $V_{in}>V_{th}$. A membrana atua como um filtro passa-baixa: flutuações rápidas de corrente são suavizadas na escala de tempo $\tau$. A resistência de entrada converte corrente em ampères ou nanoampères em um estímulo de tensão $V_{in}$ em mV.

## Dedução

### Carregamento da membrana e cruzamento do limiar

Com estímulo constante $V_{in}>V_{th}$ o tempo para atingir o limiar pela primeira vez a partir de $V(0)=0$ resolve $V_{th}=V_{in}(1-e^{-T/\tau})$. Reorganizando obtém-se $e^{-T/\tau}=1-\frac{V_{th}}{V_{in}}=\frac{V_{in}-V_{th}}{V_{in}}$, logo $T=\tau\ln\frac{V_{in}}{V_{in}-V_{th}}$. À medida que $V_{in}$ se aproxima de $V_{th}$ por cima, o argumento do logaritmo cresce sem limite e o intervalo entre disparos diverge. Para $V_{in}\gg V_{th}$ grande, o logaritmo é aproximadamente $V_{th}/V_{in}$, então $T\approx \tau V_{th}/V_{in}$ e a taxa de disparo cresce linearmente com o estímulo. Durante o carregamento, a tensão após o tempo $t$ é $V(t)=V_{in}(1-e^{-t/\tau})$, o que é útil para respostas transientes sublimiares.

## Taxa de disparo e período refratário

Sem período refratário a taxa de disparo periódica é $f=1/T=\frac{1}{\tau\ln(V_{in}/(V_{in}-V_{th}))}$. Com um período refratário absoluto $t_{ref}$ após cada reinício, cada ciclo dura $T+t_{ref}$ e $f=\frac{1}{T+t_{ref}}=\frac{1}{\tau\ln(V_{in}/(V_{in}-V_{th}))+t_{ref}}$. Em Hz a taxa é $1000/(T+t_{ref})$ quando os tempos estão em milissegundos. O período refratário limita a taxa máxima de disparo a $1/t_{ref}$ quando $V_{in}\to\infty$ porque $T\to 0$. Sem $t_{ref}$ o modelo prevê taxa de disparo ilimitada para entrada arbitrariamente grande, o que é uma das razões pelas quais um período refratário é adicionado.

## Exemplo resolvido

Tome $\tau=20$ ms, $V_{in}=30$ mV e $V_{th}=10$ mV. O tempo de cruzamento do limiar é $T=20\ln\frac{30}{30-10}=20\ln(1.5)\approx 20\cdot 0.4055=8.11$ ms. Sem período refratário a taxa é $1000/8.11\approx 123.3$ Hz. Com um período refratário absoluto de $t_{ref}=2$ ms o ciclo é $8.11+2=10.11$ ms e a taxa é $1000/10.11\approx 98.9$ Hz. Se o estímulo for apenas $V_{in}=8$ mV abaixo do limiar de 10 mV, o neurônio nunca dispara porque a tensão estacionária $V(\infty)=8$ mV permanece abaixo do limiar.

## Contraexemplo e limitações

O modelo integrador com vazamento não gera uma forma de onda de potencial de ação e não pode descrever mecanismos de iniciação do disparo, inativação de sódio ou pós-hiperpolarização. Ele supõe que a membrana é um único compartimento isopotencial e que a corrente de entrada é constante ou lenta em relação a $\tau$. Para entrada oscilatória ou ruidosa a fórmula simples de taxa de disparo com estímulo constante não se aplica. O limiar $V_{th}$ é imposto em vez de surgir da dinâmica dos canais, de modo que o modelo não pode prever como o limiar muda com a densidade de canais. Por fim, reiniciar instantaneamente ao repouso ignora a inativação residual; um período refratário apenas compensa de forma grosseira.

### Erro comum

Os estudantes frequentemente esquecem de converter milissegundos em segundos ao reportar a taxa em Hz; $1000/(T+t_{ref})$ é necessário se $T$ e $t_{ref}$ estão em ms. Outro erro é usar $V_{in}-V_{th}$ em vez de $V_{th}$ no denominador ou escrever $T=\tau\ln(V_{in}/V_{th})$, o que é impreciso próximo ao limiar. Eles também podem pensar que qualquer entrada positiva eventualmente causa disparo; por causa do vazamento, o disparo exige $V_{in}>V_{th}$.

## Conceitos relacionados

Esta aula se baseia na excitabilidade de FitzHugh-Nagumo e em EDOs lineares de primeira ordem. Ela leva a modelos de taxa populacional, integração sináptica e codificação neural.
