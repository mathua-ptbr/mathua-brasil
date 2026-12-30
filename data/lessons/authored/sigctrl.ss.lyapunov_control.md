# Equações matriciais de Lyapunov para estabilidade de controle linear

As equações de Lyapunov fornecem certificados algébricos de estabilidade para sistemas lineares sem calcular autovalores diretamente. Para uma matriz estável $A$ e uma matriz simétrica definida positiva $Q$, a equação contínua $A^TP+PA=-Q$ tem uma única solução definida positiva $P$ que define uma função de Lyapunov quadrática. A contraparte discreta usa $APA^T-P=-Q$ e a estabilidade de um escalar $a$ exige $|a|<1$.

## Definição

A equação de Lyapunov em tempo contínuo para uma matriz quadrada real $A$ é $A^TP+PA=-Q$, em que $Q=Q^T$ é tipicamente definida positiva ou semidefinida positiva. Se todos os autovalores de $A$ estiverem no semiplano esquerdo aberto e $Q>0$, existe uma única solução simétrica $P>0$. Reciprocamente, a existência de uma matriz simétrica $P>0$ que resolve a equação com $Q>0$ certifica que $A$ é Hurwitz. A equação de Lyapunov em tempo discreto é $APA^T-P=-Q$; uma matriz $A$ é Schur estável, ou seja, todos os autovalores estão dentro do disco unitário, se e somente se existe $P>0$ com $Q>0$. A solução escalar contínua é $P=q/(2a)$ para $A=-a$; a solução escalar discreta é $P=q/(1-a^2)$ para $|a|<1$.

## Soluções de Lyapunov escalares e diagonais em tempo contínuo

Para o escalar $A=-a$ com $a>0$ e $Q=q>0$, a equação torna-se $-2aP=-q$, logo $P=q/(2a)>0$. Para $A=\operatorname{diag}(-a,-b)$ diagonal e $Q=\operatorname{diag}(q_1,q_2)$ diagonal, a equação se desacopla em $P_{11}=q_1/(2a)$ e $P_{22}=q_2/(2b)$, e o traço de $P$ é a soma delas. Se $a$ ou $b$ for negativo, a solução diagonal correspondente torna-se negativa, revelando instabilidade mesmo que o outro modo seja estável.

## Equação de Lyapunov em tempo discreto

Para o escalar $A=a$ e $Q=q>0$, a equação discreta $a^2P-P=-q$ fornece $P=q/(1-a^2)$. Esta é positiva exatamente quando $|a|<1$, o que corresponde à estabilidade de Schur. Se $|a|>1$, a solução algébrica é negativa; se $|a|=1$, o denominador se anula e não existe solução finita para $q>0$. O traço ou a forma quadrática $x^TPx$ serve como função de Lyapunov cujo valor decresce a cada passo de $x^TQx$.

## Certificados de estabilidade a partir de soluções definidas positivas

Defina $V(x)=x^TPx$ com $P=P^T>0$. Ao longo das trajetórias $\dot{x}=Ax$, $\dot{V}=x^T(A^TP+PA)x=-x^TQx<0$ para $x$ não nulo sempre que $Q>0$. Essa condição de quociente de Rayleigh prova a estabilidade assintótica da origem. Em tempo discreto, $V(x[k+1])-V(x[k])=-x[k]^TQx[k]<0$ usando a equação discreta. As equações também se conectam aos gramianos de controlabilidade e observabilidade com $Q=BB^T$ ou $Q=C^TC$.

## Dedução

Para $\dot{x}=Ax$, derive $V=x^TPx$ ao longo das trajetórias para obter $\dot{V}=x^T(A^TP+PA)x$. Se $A^TP+PA=-Q$ com $P>0$ e $Q>0$, então $V$ é definida positiva e estritamente decrescente, de modo que toda trajetória converge para a origem. Reciprocamente, se $A$ é Hurwitz, $P=\int_0^{\infty}e^{A^Tt}Qe^{At}\,dt$ converge e satisfaz a equação de Lyapunov por integração por partes. A prova discreta substitui derivadas por diferenças e usa a soma telescópica $P=\sum_{k=0}^{\infty}(A^T)^kQ A^k$ quando $A$ é Schur estável.

## Exemplo resolvido

Para $A=-5$ e $Q=20$, a solução contínua é $P=20/(2\times5)=2{,}00$. Para $A=\operatorname{diag}(-2,-4)$ diagonal com $Q=\operatorname{diag}(8,12)$, as entradas diagonais são $P_{11}=8/4=2$ e $P_{22}=12/8=1{,}5$, logo o traço é 3,50. Para o escalar discreto $A=0{,}6$ e $Q=16$, $P=16/(1-0{,}36)=16/0{,}64=25{,}00$.

## Contraexemplo

Resolver a equação de Lyapunov em tempo contínuo não implica por si só estabilidade se a matriz $P$ resultante não for definida positiva. Para $A=1$ e $Q=1$, a equação $2P=-1$ fornece $P=-0{,}5$, que é negativa, e o sistema $\dot{x}=x$ é instável. De modo análogo, para o caso discreto $A=1{,}2$ e $Q=1$, $P=1/(1-1{,}44)\approx-2{,}27$ é negativa e a sequência cresce. A definição positiva de $P$ com $Q$ definida positiva é o certificado essencial.

### Erro comum

Um erro comum é aceitar qualquer solução simétrica da equação de Lyapunov sem verificar $P>0$ e $Q>0$. Outro é usar a equação contínua para um modelo discreto ou esquecer a transposta em $A$ em um dos termos, o que altera completamente a equação matricial. Por fim, observe que uma solução escalar com $a=0$ na equação contínua fornece $P$ nulo apenas se $q=0$; para $q>0$, isso sinaliza um modo que não decai, e não um modo estável.

## Conceitos relacionados

Esta aula se apoia em Modelos em espaço de estados e resposta pela exponencial matricial, Teoria de estabilidade de Lyapunov e Teste de posto de controlabilidade de Kalman e gramiano. Ela prepara Filtragem de Kalman-Bucy, LQG e robustez H-infinito e Realimentação de estados e alocação de polos de Ackermann.
