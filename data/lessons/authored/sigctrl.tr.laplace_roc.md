# Transformada de Laplace bilateral e regiões de convergência

A transformada de Laplace bilateral estende a transformada de Fourier para uma variável de frequência complexa $s=\sigma+j\omega$ e exige uma região de convergência no plano $s$. Sinais exponenciais à direita e à esquerda produzem regiões de semiplano, enquanto sinais bilaterais produzem faixas verticais. A região de convergência deve acompanhar qualquer transformada racional, pois a mesma expressão algébrica pode descrever sinais diferentes no domínio do tempo.

## Definição

A transformada de Laplace bilateral de um sinal $x(t)$ é $X(s)=\int_{-\infty}^{\infty}x(t)e^{-st}\,dt$ para valores complexos de $s$ nos quais a integral converge absolutamente. A região de convergência é uma faixa vertical aberta, um semiplano ou todo o plano, determinada por limites de crescimento de $x(t)$. Para $x(t)=Ae^{-at}u(t)$ com $a$ real, a transformada é $A/(s+a)$ e a região é $\operatorname{Re}(s)>-a$. Para $x(t)=Ae^{bt}u(-t)$ com $b$ real, a transformada é $-A/(s-b)$ e a região é $\operatorname{Re}(s)<b$.

## Exponenciais causais e avaliação dentro da RDC

No semiplano direito $\operatorname{Re}(s)>-a$, a exponencial causal $Ae^{-at}u(t)$ transforma-se em $A/(s+a)$. Calcular em um ponto real $s_0>-a$ fornece $A/(s_0+a)$. Pontos sobre ou à esquerda da reta vertical $\operatorname{Re}(s)=-a$ estão fora da região e a integral que define a transformada diverge, ainda que a expressão racional algébrica produza um valor finito nesse ponto.

## Sinais bilaterais e faixa de convergência

Um sinal $Ae^{-at}u(t)+Be^{bt}u(-t)$ com $a>0$ e $b>0$ tem uma parte exponencial à direita que converge para $\operatorname{Re}(s)>-a$ e uma parte à esquerda que converge para $\operatorname{Re}(s)<b$. A interseção é a faixa vertical $-a<\operatorname{Re}(s)<b$, uma região de largura $a+b$. Se $b\le -a$, as duas metades não se sobrepõem e a transformada bilateral não existe.

## Multiplicação por t e polos repetidos

Derivar a transformada em relação a $s$ multiplica o sinal no tempo por $-t$: $\mathcal{L}\{t x(t)\}=-dX(s)/ds$ dentro da mesma região de convergência. Para $x(t)=Ae^{-at}u(t)$, isso fornece $\mathcal{L}\{t x(t)\}=A/(s+a)^2$. A multiplicação por $t$ eleva a ordem do polo de um para dois sem alterar a fronteira vertical de convergência.

## Dedução

Integre a exponencial causal de zero a infinito: $\int_0^{\infty}Ae^{-at}e^{-st}\,dt=A/(s+a)$ desde que $\operatorname{Re}(s+a)>0$. Para a exponencial à esquerda, integre de menos infinito a zero: $\int_{-\infty}^{0}Be^{bt}e^{-st}\,dt=B/(b-s)$ desde que $\operatorname{Re}(s-b)<0$. A linearidade soma os dois termos racionais quando os dois semiplanos de convergência se sobrepõem. Derivar $X(s)$ em relação a $s$ coloca um fator $-t$ sob o sinal da integral, o que fornece $\int t x(t)e^{-st}\,dt=-dX/ds$.

## Exemplo resolvido

Para $x(t)=6e^{-2t}u(t)$, a transformada é $6/(s+2)$ em $\operatorname{Re}(s)>-2$. Em $s=3$, o valor é $6/(3+2)=1,20$. O sinal bilateral $3e^{-2t}u(t)+4e^{5t}u(-t)$ tem faixa $-2<\operatorname{Re}(s)<5$ de largura 7. Para $x(t)=4e^{-t}u(t)$, a transformada de $tx(t)$ é $4/(s+1)^2$, que em $s=2$ vale $4/9\approx0,44$.

## Contraexemplo

A exponencial $x(t)=e^{2t}u(t)$ tem transformada $1/(s-2)$ apenas para $\operatorname{Re}(s)>2$. Substituir $s=0$ na expressão racional fornece $-1/2$, mas a integral que define a transformada, $\int_0^{\infty}e^{2t}\,dt$, diverge. O valor algébrico fora da região de convergência não tem significado para esse sinal, o que demonstra por que uma transformada racional sozinha é incompleta.

### Erro comum

Um erro comum é ignorar a região de convergência e tratar transformadas racionais como únicas, sem condições. Outro é usar a fórmula unilateral em um sinal que tem uma parte à esquerda não nula, perdendo a fronteira da faixa e a contribuição do polo proveniente do tempo negativo. Determine sempre o crescimento de $x(t)$ quando $t\to+\infty$ e $t\to-\infty$ antes de escrever a região.

## Conceitos relacionados

Esta aula se apoia em estabilidade BIBO e somabilidade absoluta e transformadas de Laplace. Ela prepara Polos, zeros e resposta em frequência geométrica, Transformada Z e regiões de convergência discretas e Realimentação em malha fechada, sensibilidade e rejeição de distúrbios.
