# Status de vida conjunta e de último sobrevivente

Apólices que cobrem duas ou mais vidas dependem da sobrevivência de um status de vida conjunta ou do último sobrevivente. Um status de vida conjunta está vivo apenas enquanto todas as vidas estão vivas, ao passo que um status de último sobrevivente permanece vivo até que a última vida morra. Sob independência, as probabilidades de sobrevivência conjunta se multiplicam, e os valores de seguro e de renda vitalícia de vida conjunta decorrem de uma única probabilidade de sobrevivência combinada.

## Probabilidade de sobrevivência de vida conjunta ao longo de t anos

Para duas vidas independentes de idades $x$ e $y$, o status de vida conjunta $(xy)$ está vivo no tempo $t$ apenas quando ambas as vidas sobrevivem até $t$, de modo que ${}_t p_{xy}={}_t p_x\,{}_t p_y$. Se cada vida tem sobrevivência anual constante $p_1$ e $p_2$, então ${}_t p_{xy}=(p_1p_2)^t$. A sobrevivência ao longo de $t$ anos é $(p_1p_2)^t$; a probabilidade de que ambas estejam vivas após $t=5$ anos com $p_1=0,9$ e $p_2=0,8$ é $(0,72)^5=0,193492$. A independência é a hipótese fundamental: sem ela, o produto ${}_t p_x{}_t p_y$ superestima ou subestima a sobrevivência conjunta, dependendo da associação positiva ou negativa entre os tempos de vida.

## Valor presente da renda vitalícia antecipada de vida conjunta

Uma renda vitalícia antecipada de vida conjunta paga uma unidade no início de cada ano enquanto ambas as vidas estão vivas, de modo que seu valor presente é $1+\sum_{k\ge1}v^k\mathbf{1}_{K_x\ge k,K_y\ge k}$. Tomando as esperanças, obtém-se $\ddot a_{xy}=\sum_{k\ge0}v^k\,{}_k p_{xy}=\sum_{k\ge0}v^k(p_1p_2)^k=1/(1-p_1p_2v)$ sob sobrevivência constante. Com $p_1=0,9$, $p_2=0,8$, $i=0,05$ e $v=20/21$, $p_1p_2v=0,72(20/21)=0,685714$, logo $\ddot a_{xy}=1/0,314286=3,181818$. As rendas vitalícias de vida conjunta são menores que as rendas vitalícias de vida única porque ambas as vidas devem permanecer vivas para cada pagamento.

## Valor presente do seguro de último sobrevivente

Um seguro de último sobrevivente paga uma unidade ao final do ano da segunda morte. Seu valor presente pode ser obtido a partir dos valores de seguro de vida única por inclusão-exclusão: o instante da segunda morte é o máximo dos dois anos de morte, de modo que $A_{\overline{xy}}=A_x+A_y-A_{xy}^{\text{first}}$, em que $A_{xy}^{\text{first}}$ é o seguro pago na primeira morte, com valor presente baseado em $\min(K_x,K_y)$. Para vidas independentes com sobrevivência constante, a probabilidade de sobrevivência até a primeira morte no ano $k$ é $(p_1p_2)^k$, logo $A_{xy}^{\text{first}}=q_j v/(1-p_jv)$ com $p_j=p_1p_2$ e $q_j=1-p_j$. Com $p_1=0,9$, $p_2=0,8$, $i=0,05$, $A_x=2/3$, $A_y=0,8$ e $A_{xy}^{\text{first}}=0,848485$, obtém-se $A_{\overline{xy}}=0,666667+0,800000-0,848485=0,618182$.

## Definição e notação

Para duas vidas de idades $x$ e $y$ com probabilidades de sobrevivência conjunta ${}_t p_{xy}=\Pr(T_x>t,T_y>t)$, a renda vitalícia antecipada de vida conjunta é $\ddot a_{xy}=\sum_{k=0}^\infty v^k{}_k p_{xy}$, o seguro de primeira morte é $A_{xy}^{\text{first}}=\sum_{k=0}^\infty v^{k+1}({}_k p_{xy}-{}_{k+1}p_{xy})$, e o seguro de último sobrevivente é $A_{\overline{xy}}=A_x+A_y-A_{xy}^{\text{first}}$. Se as vidas são independentes, ${}_t p_{xy}={}_t p_x{}_t p_y$ e, sob sobrevivência anual constante $p_1,p_2$, a sobrevivência conjunta é $(p_1p_2)^t$. Todas as definições exigem momentos finitos e probabilidades de sobrevivência bem definidas.

## Hipóteses e escopo

- As duas vidas são independentes, a menos que uma fragilidade compartilhada ou um choque comum seja explicitamente modelado.
- O status de vida conjunta existe enquanto ambas as vidas estão vivas; o status de último sobrevivente existe enquanto ao menos uma vida está viva.
- Os benefícios e as rendas vitalícias são pagos nos instantes discretos indicados e dependem apenas de o status estar vivo nesse instante.
- As formas fechadas com sobrevivência constante usam probabilidades anuais de sobrevivência $p_1,p_2$ constantes ao longo dos anos e uma taxa de juros constante.

## Dedução

A independência fornece ${}_t p_{xy}=\Pr(T_x>t,T_y>t)=\Pr(T_x>t)\Pr(T_y>t)={}_t p_x{}_t p_y$, e sob sobrevivência constante isso é $(p_1p_2)^t$. Somando $v^k(p_1p_2)^k$ para $k\ge0$, obtém-se $\ddot a_{xy}=1/(1-p_1p_2v)$. Para o seguro, a primeira morte ocorre ao final do ano $k+1$ exatamente quando ambas sobrevivem $k$ anos e não ambas sobrevivem $k+1$ anos, com probabilidade ${}_k p_{xy}-{}_{k+1}p_{xy}=(p_1p_2)^k(1-p_1p_2)$. Descontando e somando, obtém-se $A_{xy}^{\text{first}}=(1-p_j)v/(1-p_jv)$ com $p_j=p_1p_2$. Para o último sobrevivente, o benefício por morte no máximo dos dois instantes de morte pode ser escrito como a soma dos dois benefícios de vida única menos o benefício de primeira morte, por identidade pontual dos indicadores, resultando em $A_{\overline{xy}}=A_x+A_y-A_{xy}^{\text{first}}$.

## Exemplo resolvido

Tome $p_1=0,9$, $p_2=0,8$, $i=0,05$, de modo que $v=20/21=0,952381$ e $p_j=0,72$. A probabilidade de sobrevivência conjunta em cinco anos é $(0,72)^5=0,193492$. A renda vitalícia antecipada de vida conjunta é $\ddot a_{xy}=1/(1-0,72(20/21))=1/(1-0,685714)=3,181818$. Os valores de vida única são $A_x=0,666667$ e $A_y=0,800000$, enquanto o seguro de primeira morte é $A_{xy}^{\text{first}}=(0,28)(0,952381)/(1-0,685714)=0,266667/0,314286=0,848485$. Portanto, o seguro de último sobrevivente é $0,666667+0,800000-0,848485=0,618182$. Como verificação, o valor de último sobrevivente é menor que o maior valor de vida única $A_y=0,8$ porque paga no mais tardio dos dois óbitos, que é descontado com mais peso.

## Contraexemplo

A independência é essencial para multiplicar as probabilidades de sobrevivência. Suponha que um acidente fatal comum mate ambas as vidas juntas com probabilidade 0,1 e, caso contrário, ambas sobrevivam com probabilidade 0,9. Então cada vida tem probabilidade marginal de sobrevivência 0,9, mas a sobrevivência conjunta é 0,9, e não $0,9^2=0,81$. Usar a fórmula do produto subestima a sobrevivência conjunta e superestima os valores da renda vitalícia de vida conjunta. De modo análogo, uma correlação de seleção positiva, como cônjuges que compartilham hábitos de longevidade, faz a sobrevivência conjunta exceder o produto das marginais.

## Erro comum

Um erro comum é confundir o status de vida conjunta $(xy)$ com o status de último sobrevivente $(\overline{xy})$. O seguro de vida conjunta paga na primeira morte, ao passo que o seguro de último sobrevivente paga na segunda morte; escrever $A_{xy}$ para o valor de último sobrevivente leva a usar as probabilidades de sobrevivência erradas e o instante esperado errado. Outro erro é multiplicar probabilidades de sobrevivência de vidas dependentes sem justificativa, ou supor que, se $p_1=0,9$ e $p_2=0,8$, a sobrevivência conjunta por ano é $0,9+0,8-1=0,7$ (a probabilidade de ao menos uma sobreviver) em vez de $0,9(0,8)=0,72$ para ambas sobreviverem.

## Conceitos relacionados

Esta aula se baseia em Valor presente do seguro de vida inteira e na Regra da multiplicação. Ela fornece a base para Rendas vitalícias reversíveis e seguros contingentes.
