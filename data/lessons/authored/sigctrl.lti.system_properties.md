# Linearidade, invariância no tempo e memória

Propriedades de sistemas como linearidade, invariância no tempo e memória determinam quais ferramentas de análise se aplicam. Sistemas LIT admitem convolução e descrições no domínio da frequência, enquanto sistemas não lineares ou variantes no tempo exigem outros métodos. Verifique a superposição e as respostas deslocadas diretamente antes de supor que um sistema é LIT.

## Definição

Um sistema $T$ mapeia um sinal de entrada $x$ em uma saída $y=T\{x\}$. Ele é linear quando $T\{ax_1+bx_2\}=aT\{x_1\}+bT\{x_2\}$ para todos os sinais e escalares $a,b$. Ele é invariante no tempo quando deslocar a entrada em $t_0$ desloca a saída na mesma quantidade: se $T\{x(t)\}=y(t)$ então $T\{x(t-t_0)\}=y(t-t_0)$. Um sistema é LIT quando ambas as propriedades valem. Ele é sem memória quando $y(t)$ depende apenas de $x(t)$ no mesmo instante. Um filtro FIR discreto causal de comprimento $M$ usa $x[n]$ até $x[n-M+1]$ e, portanto, tem memória finita abrangendo $M-1$ amostras.

## Superposição para sistemas lineares

A linearidade combina duas partes: aditividade $T\{x_1+x_2\}=T\{x_1\}+T\{x_2\}$ e homogeneidade $T\{ax\}=aT\{x\}$. A resposta a entrada nula deve ser zero para um sistema linear com estado inicial nulo. Se a resposta no instante $T$ a $x_1$ é $y_1$ e a $x_2$ é $y_2$, então a resposta a $c_1x_1+c_2x_2$ é $c_1y_1+c_2y_2$ no mesmo instante, incluindo coeficientes negativos.

## Invariância no tempo e respostas deslocadas

Invariância no tempo significa que a regra do sistema não depende do tempo absoluto do relógio. Se $y_1(t)$ é a resposta a $x_1(t)$, então a resposta a $x_2(t)=x_1(t-T_s)$ é $y_1(t-T_s)$. Calcular o valor em um instante posterior $T$ exige, portanto, calcular a resposta original em $T-T_s$. Um sistema variante no tempo, como a multiplicação por $t$, viola essa regra porque seu ganho muda com o tempo absoluto.

## Sistemas sem memória versus com memória

Um sistema sem memória no instante $n$ depende apenas de $x[n]$ nessa amostra. Um sistema com linha de atraso $y[n]=h[0]x[n]+h[1]x[n-1]+h[2]x[n-2]$ armazena as duas entradas anteriores e tem comprimento de memória dois. O comprimento de memória é contado da amostra de entrada mais antiga até a atual, de modo que um filtro FIR causal de três coeficientes abrange três amostras e dois atrasos.

## Dedução

Para um sistema LIT com resposta ao impulso $h$, a saída é a integral de superposição $y(t)=\int h(\tau)x(t-\tau)\,d\tau$. A linearidade retira os coeficientes escalares para fora da integral. A invariância no tempo permite escrever a resposta a um impulso no instante $\tau$ como $h(t-\tau)$ em vez de um núcleo separado $h(t,\tau)$. Restringir o somatório de convolução a um conjunto finito de atrasos produz a fórmula de leitura FIR e fixa o comprimento de memória.

## Exemplo resolvido

Um sistema LIT tem $y_1(T)=5$ para a entrada $x_1$ e $y_2(T)=-2$ para a entrada $x_2$. Pela linearidade, a resposta a $3x_1-2x_2$ no instante $T$ é $3(5)-2(-2)=15+4=19$. Se a resposta não deslocada é $y_1(t)=4t^2-3$, então a resposta a $x_1(t-5)$ em $t=8$ é $y_1(8-5)=4(3)^2-3=33$. Para o filtro FIR causal $y[n]=2x[n]-x[n-1]+3x[n-2]$ com $x[10]=4$, $x[9]=-2$ e $x[8]=5$, a saída é $2(4)-1(-2)+3(5)=8+2+15=25$.

## Contraexemplo

O sistema $y(t)=tx(t)$ é linear porque a multiplicação pelo número fixo $t$ é homogênea e aditiva em cada $t$. Ele não é invariante no tempo: a resposta a $x(t-1)$ é $tx(t-1)$, enquanto deslocar a resposta original $y(t)=tx(t)$ em um segundo dá $(t-1)x(t-1)$. As duas respostas diferem para toda entrada não nula, de modo que a linearidade sozinha não implica invariância no tempo.

### Erro comum

Os estudantes frequentemente testam apenas a homogeneidade com uma entrada, ou supõem que todo sistema linear é invariante no tempo. Outro erro comum é confundir o comprimento de memória com o suporte da resposta ao impulso: um sistema com três coeficientes não nulos tem dois atrasos de memória, não três. Verificar tanto a superposição quanto uma entrada deslocada detecta esses erros.

## Conceitos relacionados

Esta aula se apoia em Impulso unitário, degrau unitário e propriedade de peneiramento. Ela prepara Somatórios de convolução em tempo discreto, Causalidade e suporte da resposta ao impulso e Interconexões LIT em série, paralelo e realimentação.
