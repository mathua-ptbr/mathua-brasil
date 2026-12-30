# Leis de mortalidade de Gompertz e Makeham

As leis de Gompertz e Makeham são modelos paramétricos de mortalidade que representam o crescimento exponencial da mortalidade com a idade. Gompertz propôs uma taxa de risco proporcional a uma função exponencial da idade, e Makeham acrescentou uma taxa de risco de fundo constante para capturar a mortalidade acidental. Seus parâmetros podem ser estimados linearizando o logaritmo da mortalidade, e suas integrais de sobrevivência em forma fechada os tornam úteis tanto para a pedagogia quanto para a modelagem atuarial.

## Força de mortalidade de Gompertz B c elevado a x

A lei de Gompertz define $\mu(y)=Bc^y$ com $B>0$ e $c>1$. O parâmetro $B$ controla o nível geral da mortalidade senescente na idade zero, enquanto $c$ é o fator de crescimento anual da taxa de risco. Como $\ln\mu(y)=\ln B+(\ln c)y$, um gráfico do logaritmo da força em função da idade é uma reta com intercepto $\ln B$ e coeficiente angular $\ln c$; duas forças observadas em idades distintas determinam $B$ e $c$ exatamente. Para $B=0.0004$ e $c=1.1$, a taxa de risco na idade 50 é $0.0004(1.1^{50})\approx0.04696$ por ano.

## Força de Makeham com fundo constante A

A lei de Makeham acrescenta um termo de fundo constante, $\mu(y)=A+Bc^y$ com $A\ge0$, $B>0$ e $c>1$. A constante $A$ desloca a curva do logaritmo da mortalidade para cima sem alterar seu coeficiente angular, o que melhora o ajuste em idades jovens e adultas médias, nas quais acidentes e causas não senescentes contribuem. Para estimar os parâmetros de Makeham a partir de três idades, subtraia taxas de risco consecutivas para eliminar $A$: se $\mu(y_2)-\mu(y_1)=B c^{y_1}(c^{d}-1)$ e $\mu(y_3)-\mu(y_2)=B c^{y_2}(c^{d}-1)$ para espaçamento igual $d$, sua razão é $c^d$. Assim, $c$ vem das diferenças de taxas de risco, $B$ de uma diferença e, em seguida, $A$ de um nível.

## Sobrevivência de Gompertz em um intervalo de idade

Integrar a taxa de risco fornece funções de sobrevivência em forma fechada. Para Gompertz, $\int_0^x Bc^y\,dy=B(c^x-1)/\ln c$, então $S(x)=\exp(-B(c^x-1)/\ln c)$. A sobrevivência a partir da idade $x$ por $t$ anos é $\exp(-Bc^x(c^t-1)/\ln c)$, porque a integral sobre $[x,x+t]$ é $Bc^x(c^t-1)/\ln c$. Para Makeham, a taxa de risco acumulada acrescenta $Ax$ à integral de Gompertz, dando $S(x)=\exp(-Ax-B(c^x-1)/\ln c)$. Essas expressões são válidas para $c>1$ e $B\ge0$, e se reduzem à sobrevivência exponencial quando $B=0$ na família de Makeham.

## Definição e notação

A força de mortalidade de Gompertz é $\mu(y)=Bc^y$ para constantes $B>0$ e $c>1$ em idades $y\ge0$. A força de Makeham é $\mu(y)=A+Bc^y$ com $A\ge0$ e as mesmas restrições sobre $B$ e $c$. A sobrevivência em um intervalo $[x,x+t]$ é $\exp(-\int_x^{x+t}\mu(y)\,dy)$, que para Gompertz é igual a $\exp(-Bc^x(c^t-1)/\ln c)$ e para Makeham multiplica isso por $\exp(-At)$.

## Hipóteses e escopo

- A taxa de risco é determinística e contínua na idade, com $c>1$ descrevendo o aumento da mortalidade senescente.
- Os parâmetros $A,B,c$ são constantes no intervalo de idades modelado; nenhuma variação de coorte, período ou seleção é representada.
- A função de sobrevivência usa a taxa de risco acumulada desde o nascimento, então aplicar $S(x)$ exige um valor de fronteira consistente com os mesmos parâmetros.
- Os modelos são válidos apenas enquanto a taxa de risco permanece finita e o crescimento exponencial não cria estouro numérico além do intervalo de idades pretendido.

## Dedução

Para Gompertz, $\int c^y\,dy=c^y/\ln c$, então $\int_0^x Bc^y\,dy=B(c^x-1)/\ln c$ e $S(x)=e^{-H(x)}$. Em um intervalo, a mesma primitiva dá $\int_x^{x+t}Bc^y\,dy=B(c^{x+t}-c^x)/\ln c=Bc^x(c^t-1)/\ln c$. Dividir $S(x+t)$ por $S(x)$ cancela o termo $B/\ln c$ e deixa $\exp(-Bc^x(c^t-1)/\ln c)$. Para Makeham, $\int_0^x(A+Bc^y)\,dy=Ax+B(c^x-1)/\ln c$, então a sobrevivência é a sobrevivência de Gompertz multiplicada por $e^{-Ax}$, e a sobrevivência em um intervalo de modo semelhante se multiplica por $e^{-At}$.

## Exemplo resolvido

Tome uma lei de Gompertz com $B=0.0004$ e $c=1.1$. Primeiro $1.1^{50}\approx117.39085$, então $\mu(50)=0.0004(117.39085)=0.046956$ por ano. Nos próximos 10 anos, $1.1^{10}\approx2.593742$, então $c^{10}-1=1.593742$ e a taxa de risco acumulada é $0.046956(1.593742)/\ln(1.1)=0.046956(16.7210)=0.7851$. Assim, ${}_{10}p_{50}=e^{-0.7851}=0.4561$. Se, em vez disso, uma lei de Makeham tiver $A=0.002$ com os mesmos $B$ e $c$, então $\mu(50)=0.002+0.046956=0.048956$, e a sobrevivência de dez anos se torna $e^{-0.7851-0.002(10)}=e^{-0.8051}=0.4470$.

## Contraexemplo

Extrapolar um ajuste de Gompertz para idades muito avançadas pode produzir taxas de risco que excedem um ou tornar a sobrevivência numericamente indistinguível de zero, mesmo que a fórmula permaneça algébrica. Por exemplo, com $c=1.15$ e $B=0.001$, na idade 90 a taxa de risco é $0.001(1.15^{90})\approx0.001(292000)=292$ por ano, o que é absurdo como risco anual realista e mostra que o modelo é uma lei empírica local, e não uma descrição biológica universal. De modo semelhante, ajustar Makeham com um $A$ negativo a dados em idades médias pode produzir uma força negativa em idades jovens, violando a não negatividade exigida para uma taxa de risco válida.

## Erro comum

Um deslize algébrico comum é escrever $S(x)=\exp(-Bc^x/\ln c)$ e esquecer o termo $-B/\ln c$ da integração no extremo inferior, o que faz $S(0)\ne1$. Outro erro frequente é estimar $\ln c$ a partir da razão de duas taxas de risco em vez da diferença de logaritmos: $\mu(y_2)/\mu(y_1)=c^{y_2-y_1}$, então $\ln(\mu(y_2)/\mu(y_1))=(y_2-y_1)\ln c$. Confundir o fator de crescimento $c$ com o coeficiente angular $\ln c$ no expoente da sobrevivência produz uma taxa de risco com a taxa de crescimento errada.

## Conceitos relacionados

Esta aula se baseia em Força de mortalidade e integração da taxa de risco. Ela fornece a base para os modelos de sobrevivência de De Moivre e Weibull.
