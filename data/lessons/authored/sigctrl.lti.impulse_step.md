# Impulso unitário, degrau unitário e propriedade de amostragem

O impulso unitário e o degrau unitário são as duas distribuições elementares que codificam a comutação e a amostragem no processamento de sinais. O impulso tem área unitária concentrada em um ponto e atua sobre uma função de teste amostrando seu valor. O degrau é ativado em um dado instante e integra-se a uma rampa, o que conecta as fórmulas de derivada e de convolução.

## Definição

O degrau unitário contínuo é $u(t)=0$ para $t<0$ e $u(t)=1$ para $t>0$, com o valor em $t=0$ fixado por convenção ou deixado indefinido. O impulso de Dirac $\delta(t)$ é definido por $\int_{-\infty}^{\infty}\phi(t)\delta(t)\,dt=\phi(0)$ para toda função de teste $\phi$ contínua na origem e por ter suporte em $t=0$. Impulsos deslocados obedecem a $\int\phi(t)\delta(t-t_0)\,dt=\phi(t_0)$ e $\int\phi(t)\delta(at-t_0)\,dt=\phi(t_0/a)/|a|$ para $a\neq0$. O impulso unitário discreto é $\delta[n]=1$ em $n=0$ e zero nos demais pontos, e o degrau unitário discreto é $u[n]=1$ para $n\ge0$ e zero para $n<0$.

## Amostragem e integrais amostradas

A propriedade de amostragem transforma uma integral contra $\delta(t-t_0)$ na avaliação da função de teste em $t=t_0$. Para um polinômio como $p(t)=at^2+bt+c$, a integral ao longo de todo o tempo é simplesmente $p(t_0)$. Para um argumento escalonado $\delta(at-t_0)$, primeiro reescreva-o como $\delta(t-t_0/a)/|a|$ e depois calcule o valor em $t_0/a$ com o fator extra $1/|a|$.

## Degraus, impulsos e integração

No sentido das distribuições, a derivada de $u(t)$ é $\delta(t)$, e $\int_{-\infty}^{T}\delta(t-t_0)\,dt=u(T-t_0)$ para $t_0\neq T$. Um sinal composto por um degrau de altura $A$ e um impulso de peso $B$ em $t_0$ integra-se a $AT+B$ em qualquer extremo $T>t_0$. No tempo discreto, acumular um bloco de altura $A$ de comprimento $M$ mais um impulso de peso $B$ resulta em $AM+B$ assim que o limite superior alcança todo o suporte.

## Causalidade e convenções de valor inicial

O degrau e o impulso são distribuições causais porque seu suporte está em $t\ge0$ ou $n\ge0$. Diferentes livros didáticos atribuem valores distintos a $u(0)$, e o valor em um único ponto não altera nenhuma integral. O teste prático para uma resposta ao impulso causal é que ela se anula para tempos negativos, e não que tenha um valor particular na origem.

## Dedução

Aproxime $\delta(t)$ por pulsos retangulares estreitos de altura $1/\epsilon$ e largura $\epsilon$ centrados em zero. Integrar uma função contínua $\phi(t)$ contra esse pulso fornece a média de $\phi$ em um intervalo de largura $\epsilon$, que tende a $\phi(0)$ quando $\epsilon\to0^+$. Uma mudança de variável $u=at$ em $\int\phi(t)\delta(at-t_0)\,dt$ produz o fator jacobiano $1/|a|$ e coloca a amostra em $t=t_0/a$. Integrar $\delta(t-t_0)$ de $-\infty$ a $T$ acumula zero até que o impulso entre no intervalo e, em seguida, uma unidade a partir daí, o que é o degrau unitário deslocado.

## Exemplo resolvido

Calcule $\int_{-\infty}^{\infty}(3t^2-2t+1)\delta(t-4)\,dt$. A amostragem avalia o polinômio em $t=4$, resultando em $3(16)-2(4)+1=48-8+1=41$. Em seguida, para $x(t)=4u(t)+5\delta(t-2)$, integre de $-\infty$ a 7: o degrau contribui com $4\times7=28$ e o impulso contribui com 5, de modo que o total é 33. No tempo discreto, $x[k]=2$ em $0\le k\le4$ mais $3\delta[k-2]$ tem soma acumulada $2\times5+3=13$ em qualquer índice superior pelo menos igual a quatro.

## Contraexemplo

Uma afirmação tentadora é $\int f(t)\delta(2t-4)\,dt=f(4)$. O impulso escalonado satisfaz $\delta(2t-4)=\delta(t-2)/2$, então a integral é igual a $f(2)/2$. Para $f(t)=t^2$ o valor verdadeiro é 2, enquanto a avaliação ingênua em $t=4$ dá 16, mostrando que ignorar o fator de escala é inválido.

### Erro comum

O erro mais comum é omitir o fator $1/|a|$ quando o argumento do impulso está escalonado, ou inverter o sinal do peso do impulso ao movê-lo através de uma integral. Outro erro é tratar $\delta(t)$ como uma função comum com valor infinito em zero, em vez de usar sua propriedade de amostragem.

## Conceitos relacionados

Esta aula se apoia em Sinais contínuos e discretos, energia e potência. Ela prepara Linearidade, invariância no tempo e memória e Integrais de convolução em tempo contínuo.
