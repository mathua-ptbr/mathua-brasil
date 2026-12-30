# Equação diferencial de Thiele para reservas contínuas

A equação diferencial de Thiele descreve como uma reserva de apólice em tempo contínuo evolui entre aniversários da apólice. Ela equilibra o crescimento da reserva à força de juros, a receita de prêmios e a liberação da reserva por morte contra o pagamento do capital segurado por morte. A equação de Thiele fundamenta os cálculos de reservas contínuas e se generaliza para modelos de Markov com múltiplos estados.

## Derivada de Thiele em uma duração de apólice

Para uma apólice de vida inteira contínua com reserva $V(t)$ na duração $t$, força de juros $\delta$, taxa de prêmio $P$, força de mortalidade $\mu_{x+t}$ e capital segurado por morte $B$, a equação diferencial de Thiele é $\frac{dV}{dt}=\delta V(t)+P-\mu_{x+t}(B-V(t))$. O termo $\delta V$ é a receita de investimento sobre a reserva, $P$ é a receita de prêmios, e $-\mu(B-V)$ é o custo líquido esperado de mortalidade após reconhecer que a reserva é liberada por morte. Em uma duração dada com $V=2{,}000$, $\delta=0.05$, $P=600$, $\mu=0.02$ e $B=100{,}000$, a derivada é $0.05(2{,}000)+600-0.02(98{,}000)=100+600-1{,}960=-1{,}260$ por ano.

## Reserva de equilíbrio da equação de Thiele

Igualando $dV/dt=0$ obtém-se a reserva de equilíbrio $V^*=(\mu B-P)/(\mu+\delta)$. Nesse nível, a receita de investimento mais o prêmio compensam exatamente o encargo de mortalidade sobre o montante líquido em risco. Com $\mu=0.02$, $B=100{,}000$, $P=1{,}800$ e $\delta=0.05$, $V^*=(2{,}000-1{,}800)/0.07=2{,}857.14$. Se $P$ for maior que o prêmio líquido $\mu B$, a reserva de equilíbrio é negativa, significando que a apólice está sobrefinanciada em relação ao seu risco; se $P$ for menor, o equilíbrio é positivo e uma reserva inicial abaixo dele cresce em direção a ele.

## Solução de Thiele ao longo do tempo sob forças constantes

Sob $\mu$, $\delta$ e $P$ constantes, a equação de Thiele é linear com coeficientes constantes e sua solução é $V(t)=V^*+(V(0)-V^*)e^{(\mu+\delta)t}$, onde $V^*=(\mu B-P)/(\mu+\delta)$. Com $V(0)=0$, $B=100{,}000$, $P=2{,}200$, $\mu=0.02$ e $\delta=0.05$, $V^*=(2{,}000-2{,}200)/0.07=-2{,}857.14$; em $t=5$, $V(5)=-2{,}857.14+(0+2{,}857.14)e^{0.35}=-2{,}857.14+2{,}857.14(1.419068)=1{,}197.34$. A solução separa a reserva de equilíbrio particular do desvio exponencial homogêneo, cuja taxa de crescimento é $\mu+\delta$.

## Definição e notação

A equação diferencial de Thiele para uma apólice de vida inteira contínua com reserva $V(t)$, força de juros $\delta$, taxa de prêmio contínua $P$, força de mortalidade $\mu_{x+t}$ e capital segurado por morte $B$ é $V'(t)=\delta V(t)+P-\mu_{x+t}(B-V(t))$. A reserva de equilíbrio para forças constantes é $V^*=(\mu B-P)/(\mu+\delta)$, e sob forças constantes com reserva inicial $V(0)=V_0$ a solução é $V(t)=V^*+(V_0-V^*)e^{(\mu+\delta)t}$. A equação exige $\delta$ e $\mu$ finitos e um capital segurado por morte e uma taxa de prêmio bem definidos em cada duração.

## Hipóteses e escopo

- O benefício da apólice $B$ é pago imediatamente no momento da morte em um modelo de tempo contínuo, e os prêmios são pagos continuamente à taxa $P$ enquanto o segurado estiver vivo.
- Os juros são creditados continuamente à força constante $\delta$, e a mortalidade segue a força $\mu_{x+t}$ condicionada à sobrevivência.
- As reservas são reservas de prêmio líquido sem despesas, cancelamentos ou impostos, a menos que estes sejam adicionados como termos explícitos na equação diferencial.
- A solução de forças constantes assume que $\mu$ e $\delta$ são constantes ao longo do intervalo de tempo e que $P$ e $B$ não mudam.

## Dedução

Considere um intervalo curto $[t,t+dt]$. A reserva cresce pela receita de investimento $\delta V\,dt$ e pela receita de prêmios $P\,dt$. Durante o intervalo, com probabilidade aproximadamente $\mu_{x+t}\,dt$ o segurado morre; a seguradora paga $B$ e libera a reserva $V$, resultando em uma saída líquida $B-V$. Com probabilidade $1-\mu\,dt$ a apólice permanece em vigor e a reserva continua. Igualando a variação da reserva ao fluxo de caixa líquido esperado obtém-se $dV=(\delta V+P)dt-\mu(B-V)dt$. Dividindo por $dt$ obtém-se a equação de Thiele. Quando $\mu$, $\delta$, $P$ e $B$ são constantes, reescreva a equação como $V'=(\mu+\delta)V-(\mu B-P)$; a solução particular é a constante $V^*=(\mu B-P)/(\mu+\delta)$, e a solução homogênea adiciona uma constante vezes $e^{(\mu+\delta)t}$. Ajustando $V(0)=V_0$ obtém-se a solução apresentada.

## Exemplo resolvido

Considere $V=2{,}000$, $\delta=0.05$, $P=600$, $\mu=0.02$ e $B=100{,}000$. A derivada de Thiele é $V'=0.05(2{,}000)+600-0.02(100{,}000-2{,}000)=100+600-1{,}960=-1{,}260$ por ano. Para o equilíbrio com $\mu=0.02$, $B=100{,}000$, $P=1{,}800$ e $\delta=0.05$, $V^*=(2{,}000-1{,}800)/(0.02+0.05)=2{,}857.14$. Para a solução com $V(0)=0$, $P=2{,}200$, $\mu=0.02$, $\delta=0.05$ e $t=5$, $V^*=(2{,}000-2{,}200)/0.07=-2{,}857.14$ e $V(5)=-2{,}857.14+(0+2{,}857.14)e^{0.35}=1{,}197.34$. Derivando $V(t)$ obtém-se $V'(t)=0.07(V(t)+2{,}857.14)$, o que confere com $\delta V+P-\mu(B-V)$.

## Contraexemplo

A equação de Thiele conforme enunciada assume um único estado vivo e um capital segurado por morte pago imediatamente. Se o benefício for pago no final do ano em vez de continuamente, o termo $\mu(B-V)$ é substituído por uma recursão discreta e a equação diferencial não se aplica diretamente. Se houver cancelamentos, a equação deve adicionar um termo de resgate $-\lambda(S-V)$ onde $S$ é o valor de resgate; omiti-lo superestima o crescimento da reserva porque apólices canceladas removem passivos e liberam reservas. Outra falha é fazer $\mu+\delta=0$ na solução exponencial e dividir por zero em $V^*$; em $\mu=-\delta$ a solução homogênea é constante ou linear dependendo do termo forçante, e a fórmula de forças constantes deve ser substituída pela solução linear limite.

## Erro comum

Um erro comum é escrever o termo de mortalidade como $-\mu B$ em vez de $-\mu(B-V)$. A reserva é liberada por morte, então apenas o excesso do benefício sobre a reserva é um custo líquido; usar $-\mu B$ superestima o arrasto sobre a reserva. Outro erro é tratar a taxa de prêmio contínua $P$ como um prêmio anual discreto sem ajustar o momento, ou usar a recursão discreta com forças contínuas sem tomar o limite. Na solução de forças constantes, erros de sinal entre $P-\mu B$ e $\mu B-P$ invertem se a reserva cresce ou decai afastando-se do equilíbrio.

## Conceitos relacionados

Esta aula se baseia em Relações recursivas de reservas e montante líquido em risco e em EDOs lineares de primeira ordem. Ela fornece a base para modelos de seguro de Markov com múltiplos estados.
