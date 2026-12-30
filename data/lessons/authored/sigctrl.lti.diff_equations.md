# Equações de diferenças lineares com coeficientes constantes

As equações de diferenças lineares com coeficientes constantes descrevem sistemas recursivos de tempo discreto usando saídas passadas e entradas presentes ou passadas. Com repouso inicial nulo, elas definem sistemas LIT causais cujas respostas ao impulso seguem recorrências homogêneas após a primeira amostra. Os casos de primeira e segunda ordem revelam os papéis dos coeficientes de realimentação e das condições iniciais.

## Definição

Uma equação de diferenças linear com coeficientes constantes de ordem $N$ é $\sum_{k=0}^{N}a_k y[n-k]=\sum_{j=0}^{M}b_j x[n-j]$ com $a_0\neq0$, normalizada para uma recorrência mônica $y[n]=-\sum_{k=1}^{N}(a_k/a_0)y[n-k]+\sum_{j=0}^{M}(b_j/a_0)x[n-j]$. Uma solução causal com repouso inicial assume $y[n]=0$ para todo $n$ antes de a primeira entrada chegar. A equação pode conter tanto termos recursivos de realimentação quanto termos de entrada diretos (feedforward).

## Resposta ao degrau de primeira ordem

Para $y[n]=ay[n-1]+bx[n]$ com $|a|<1$, repouso nulo e entrada degrau unitário $x[n]=u[n]$, as primeiras amostras são $y[0]=b$, $y[1]=b(1+a)$ e, em geral, $y[N]=b(1-a^{N+1})/(1-a)$. A resposta sobe a partir de zero e se aproxima do valor de regime permanente $b/(1-a)$. A fórmula falha para $a=1$, em que a soma cresce linearmente como $b(N+1)$.

## Decaimento homogêneo

Com entrada nula, a recorrência é $y[n]=ay[n-1]$ e $y[0]$ é determinado pela condição inicial ou pela primeira amostra do impulso. Desenrolando, obtém-se $y[N]=y[0]a^N$. Para $|a|<1$ a saída decai em direção a zero; para $a<-1$ ela alterna com magnitude crescente; para $a=1$ ela mantém seu valor inicial. O sinal de $a$ controla a alternância, enquanto $|a|$ controla o decaimento.

## Resposta ao impulso de segunda ordem

Para $y[n]=ay[n-1]+by[n-2]+x[n]$ com repouso, o impulso unitário $x[n]=\delta[n]$ fornece $y[0]=1$, $y[1]=a$, $y[2]=a^2+b$ e $y[3]=a^3+2ab$. Cada nova amostra combina as duas saídas anteriores até que o impulso forçante tenha passado. A estabilidade depende de as raízes características de $r^2-ar-b=0$ estarem dentro do círculo unitário.

## Dedução

Para a resposta ao degrau de primeira ordem, itere $y[n]=a y[n-1]+b$ partindo de $y[-1]=0$: $y[n]=b(1+a+\cdots+a^n)$. Multiplique por $1-a$ para telescopar a soma finita, obtendo $b(1-a^{n+1})/(1-a)$ para $a\neq1$. Para o caso homogêneo, a indução fornece $y[n]=a^n y[0]$. Para a resposta ao impulso de segunda ordem, aplique a recorrência com $x[0]=1$ e $x[n]=0$ para $n\ge1$, substituindo então os dois valores anteriores a cada passo.

## Exemplo resolvido

Para $y[n]=0.5y[n-1]+4x[n]$ em repouso com $x[n]=u[n]$, o valor em $n=3$ é $4(1-0.5^4)/(1-0.5)=4(0.9375)/0.5=7.5$. Para a equação homogênea $y[n]=0.8y[n-1]$ com $y[0]=10$, o valor em $n=4$ é $10(0.8)^4=10(0.4096)=4.096\approx4.10$. Para $y[n]=2y[n-1]-y[n-2]+\delta[n]$ em repouso, $y[0]=1$, $y[1]=2$, $y[2]=2(2)-1=3$ e $y[3]=2(3)-2=4$, coincidindo com $a^3+2ab=8-4=4$.

## Contraexemplo

Pode-se supor que toda equação recursiva decai em direção a zero. A equação $y[n]=2y[n-1]$ com $y[0]=1$ fornece, em vez disso, $y[n]=2^n$, que cresce sem limite. Mesmo o coeficiente limitado $a=-1$ fornece $y[n]=(-1)^n$, que nunca decai e não tem limite. A estabilidade exige as raízes características, e não apenas uma lista finita de coeficientes.

### Erro comum

Um erro frequente é impor o repouso inicial em $n=0$ em vez de antes da primeira entrada, deslocando todas as amostras. Outro é substituir $y[-1]=0$ em uma recorrência cuja entrada chegou antes, ou usar a fórmula geométrica da resposta ao degrau em $a=1$, em que o denominador se anula. Escreva sempre as duas ou três primeiras amostras explicitamente antes de generalizar.

## Conceitos relacionados

Esta aula se apoia em Somas de convolução em tempo discreto e Recorrências lineares. Ela prepara para a Transformada Z e regiões de convergência discretas e para a Transformada Z inversa via frações parciais e resíduos.
