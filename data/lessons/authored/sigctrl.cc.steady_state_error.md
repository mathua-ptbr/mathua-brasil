# Tipo de sistema e erros de rastreamento em regime permanente

O erro de rastreamento em regime permanente mede quão fielmente uma malha de realimentação estável segue comandos de referência polinomiais após os transientes decaírem. O teorema do valor final converte a função de transferência de erro em constantes de erro determinadas pelo número de integradores em malha aberta. O tipo de sistema organiza o rastreamento de referências do tipo degrau, rampa e parabólica em uma classificação compacta.

## Definição

Para uma malha estável de realimentação unitária com função de transferência de malha aberta $G(s)$, o erro é $E(s)=R(s)/(1+G(s))$ e o erro em regime permanente é $e_{ss}=\lim_{s\to0}sE(s)$, desde que todos os polos de malha fechada estejam estritamente no semiplano esquerdo. O tipo de sistema é o inteiro $n$ igual ao número de polos de $G(s)$ em $s=0$. As constantes de erro de posição, velocidade e aceleração são $K_p=\lim_{s\to0}G(s)$, $K_v=\lim_{s\to0}sG(s)$ e $K_a=\lim_{s\to0}s^2G(s)$. Para um degrau de altura $A$, $e_{ss}=A/(1+K_p)$ quando $n=0$; para uma rampa $Rt$, $e_{ss}=R/K_v$ quando $n=1$; para $Ct^2/2$, $e_{ss}=C/K_a$ quando $n=2$.

## Tipo 0 e rastreamento de degrau

Uma planta do tipo 0 tem ganho DC finito e não nulo $K_p$. Sua resposta ao degrau se estabiliza com um erro de posição não nulo $e_{ss}=A/(1+K_p)$. Adicionar um integrador na malha torna o tipo do sistema pelo menos um e leva o erro ao degrau a zero. A constante de erro aumenta com o ganho da planta, mas o ganho finito por si só nunca elimina completamente o erro ao degrau do tipo 0.

## Tipo 1 e rastreamento de rampa

Uma função de transferência de malha aberta do tipo 1 tem um polo na origem, por exemplo $G(s)=K/[s(\tau s+1)]$. Então $K_v=K/\tau$ em geral e $K_v=K$ quando $\tau=1$, de modo que uma rampa de inclinação $R$ deixa um erro de velocidade constante $R/K_v$. Uma entrada degrau deixa erro em regime permanente nulo. Aumentar o ganho de velocidade reduz o atraso na rampa ao custo de menor margem de fase e maior sobressinal.

## Tipo 2 e rastreamento parabólico

Uma malha do tipo 2 tem dois polos de malha aberta na origem e constante de aceleração finita $K_a$. Para a entrada parabólica $Ct^2/2$, o erro em regime permanente é $C/K_a$. Um sistema do tipo 2 rastreia entradas constantes e em rampa com erro nulo e apenas atrasa uma referência em aceleração por uma quantidade constante. Entradas de referência de ordem superior ao tipo da malha produzem erro ilimitado à medida que o tempo cresce.

## Dedução

Aplique o teorema do valor final a $E(s)=R(s)/(1+G(s))$. Para um degrau unitário $R(s)=1/s$, $e_{ss}=\lim_{s\to0}1/(1+G(s))=1/(1+K_p)$ quando $G(0)$ é finito e não nulo; multiplicar por $A$ multiplica o resultado. Para uma rampa $R(s)=1/s^2$, o limite é $\lim_{s\to0}1/(s(1+G(s)))=1/\lim_{s\to0}sG(s)=1/K_v$ quando $K_v$ é finito e não nulo. Para uma parábola $R(s)=1/s^3$, o limite fornece $1/K_a$. Cada fórmula exige que o polinômio característico de malha fechada seja de Hurwitz, para que o teorema do valor final se aplique.

## Exemplo resolvido

Uma planta do tipo 0 $G(s)=9/(s+1)$ excitada por um degrau de altura 5 tem $K_p=9$ e erro $5/(1+9)=0,50$. Uma planta do tipo 1 $G(s)=25/[s(s+1)]$ excitada por uma rampa $r(t)=5t$ tem $K_v=25$ e erro $5/25=0,20$. Uma planta do tipo 2 $G(s)=50/[s^2(s+1)]$ excitada por $r(t)=10t^2/2$ tem $K_a=50$ e erro $10/50=0,20$.

## Contraexemplo

O teorema do valor final não pode ser aplicado cegamente a uma malha fechada instável. Considere uma planta $G(s)=K/(s-1)$ com realimentação negativa unitária e $K=0,5$. O polinômio característico é $s-1+0,5=s-0,5$, com um polo no semiplano direito em 0,5, de modo que a resposta ao degrau diverge. A expressão algébrica $K_p=-0,5$ sugeriria um erro finito $1/(1-0,5)=2$, mas o erro verdadeiro é ilimitado porque o limite $e(\infty)$ não existe.

### Erro comum

Erros frequentes incluem contar o integrador do controlador duas vezes, aplicar as constantes de erro de rampa e parábola ao tipo de sistema errado e usar o teorema do valor final sem verificar a estabilidade de malha fechada. Lembre-se também de que o tipo de sistema é definido pelos polos de malha aberta na origem da função de transferência de malha, e não pelo número de integradores em um bloco individual isolado.

## Conceitos relacionados

Esta aula se apoia em Realimentação de malha fechada, sensibilidade e rejeição de distúrbios. Ela prepara o Critério algébrico de estabilidade de Routh-Hurwitz, a Arquitetura de controle PID e compromissos de sintonia e a Margem de ganho, margem de fase e robustez.
