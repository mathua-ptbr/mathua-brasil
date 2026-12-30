# Força constante e hipóteses de idade fracionária de Balducci

Força constante de mortalidade e a hipótese de Balducci fornecem duas pontes alternativas entre os valores anuais da tábua de vida e as idades fracionárias. A força constante torna a sobrevivência exponencial dentro do ano e preserva uma taxa de risco constante, enquanto Balducci torna a probabilidade condicional de morte no restante do ano linear na fração restante. Comparar as duas com a UDD (distribuição uniforme das mortes) esclarece como as hipóteses de idade fracionária alteram prêmios e reservas.

## Força constante implícita pela mortalidade anual

Sob força constante dentro de um ano, uma vida com idade $x$ tem taxa de risco $\mu$ constante para $0\le s\le1$, de modo que ${}_s p_x=e^{-\mu s}$. Em $s=1$, isso dá $p_x=e^{-\mu}$ e, portanto, $\mu=-\ln p_x=-\ln(1-q_x)$. A aproximação $\mu\approx q_x+q_x^2/2+\cdots$ mostra por que a força constante é ligeiramente maior que a probabilidade anual de morte $q_x$ para mortalidade moderada. Por exemplo, com $q_x=0,10$, $\mu=-\ln 0,90=0,105361$ por ano, enquanto a força inicial pela UDD seria de apenas 0,10.

## Sobrevivência ao longo de t anos sob força constante

Sob força constante ao longo de vários anos, a sobrevivência a partir da idade $x$ por $t$ anos é ${}_t p_x=e^{-\mu t}=(1-q_x)^t$, em que $q_x$ é a probabilidade de morte em um ano e $\mu=-\ln(1-q_x)$. A sobrevivência fracionária é $(1-q_x)^s$ para qualquer $s\ge0$, e a força na idade $x+s$ é igual à força na idade $x$ ao longo de todo o intervalo. Com $q_x=0,10$ e $t=5$, a sobrevivência de cinco anos é $0,90^5=0,590490$, enquanto a sobrevivência de meio ano é $0,90^{0,5}=0,948683$. A curva de força constante fica abaixo da curva linear da UDD $1-sq_x$ em tempos fracionários porque o decaimento exponencial é convexo.

## Sobrevivência fracionária de Balducci

A hipótese de Balducci especifica o outro extremo do ano ao supor $q_{x+s}=(1-s)q_x$: a probabilidade de morrer antes da idade $x+1$ para uma vida viva em $x+s$ decresce linearmente à medida que $s$ aumenta. Substituindo $q_{x+s}=1-p_{x+s}$, obtém-se $p_{x+s}=1-(1-s)q_x=s+(1-s)p_x$. Multiplicando as duas partes da sobrevivência, ${}_s p_x\,p_{x+s}=p_x$, chega-se à fórmula explícita ${}_s p_x=\frac{p_x}{1-(1-s)q_x}=\frac{p_x}{s+(1-s)p_x}$ para $0\le s\le1$. Em $s=0$, isso é igual a $p_x/p_x=1$, e em $s=1$ é igual a $p_x$. Para $q_x=0,10$ e $s=0,5$, Balducci dá $0,90/(0,5+0,45)=0,90/0,95=0,947368$, em comparação com 0,95 pela UDD e 0,948683 pela força constante.

## Definição e notação

Sob força constante em um ano, $\mu_{x+s}=\mu$ para $0\le s<1$, de modo que ${}_s p_x=\exp(-\mu s)$ e $q_x=1-e^{-\mu}$. Equivalentemente, ${}_s p_x=(1-q_x)^s$ para $s$ fracionário. Sob a hipótese de Balducci, $q_{x+s}=(1-s)q_x$ para $0\le s\le1$, equivalentemente ${}_s p_x=\frac{1-q_x}{1-(1-s)q_x}$ com $0\le q_x<1$. Ambas as definições exigem $0\le q_x<1$ e são aplicadas dentro de um ano de idade.

## Hipóteses e escopo

- A força constante supõe que a taxa de risco não muda dentro do ano, de modo que a mortalidade é exponencial no tempo fracionário.
- Balducci supõe que a probabilidade de morte no restante do ano $q_{x+s}$ decresce linearmente em $s$, de $q_x$ em $s=0$ até zero em $s=1$.
- Ambas as hipóteses exigem $0\le q_x<1$; em $q_x=1$, o denominador de Balducci $1-(1-s)q_x$ pode se anular em $s=0$ e a força constante é infinita.
- Cada hipótese é local a um ano; aplicá-la ao longo de vários anos exige repetir a conversão anual.

## Dedução

Para força constante, a relação de taxa de risco $S'(t)/S(t)=-\mu$ integra-se para $S(t)=e^{-\mu t}$. Com $S(1)=p_x$, obtém-se $\mu=-\ln p_x$ e ${}_s p_x=S(s)=e^{s\ln p_x}=p_x^s=(1-q_x)^s$. Para Balducci, parte-se de $q_{x+s}=(1-s)q_x$, logo $p_{x+s}=1-(1-s)q_x$. Como $p_{x+s}=l_{x+1}/l_{x+s}$ e ${}_s p_x=l_{x+s}/l_x$, o produto é $p_x$; portanto ${}_s p_x=p_x/p_{x+s}=p_x/(1-(1-s)q_x)$. Reescrevendo $1-(1-s)q_x=s+(1-s)p_x$, obtém-se a forma equivalente $p_x/(s+(1-s)p_x)$.

## Exemplo resolvido

Seja $q_x=0,10$ e considere a sobrevivência fracionária até $s=0,5$. Sob força constante, $\mu=-\ln(0,90)=0,105361$ e ${}_{0,5}p_x=0,90^{0,5}=0,948683$. Sob Balducci, ${}_{0,5}p_x=0,90/(1-0,5(0,10))=0,90/0,95=0,947368$. Sob UDD, ${}_{0,5}p_x=1-0,5(0,10)=0,95$. Para $q_x=0,10$ em um ano, a força constante também dá $\mu=0,105361$ por ano, enquanto a UDD implica força inicial $\mu_x=q_x=0,10$ e força no fim do ano $q_x/(1-q_x)=0,111111$. As três hipóteses, portanto, divergem em cerca de 0,0013 a 0,0026 na sobrevivência de meio ano nesse nível de mortalidade.

## Contraexemplo

Se $q_x$ é próximo de um, Balducci pode produzir sobrevivência fracionária extrema. Tome $q_x=0,90$ e $s=0,5$: Balducci dá ${}_{0,5}p_x=0,10/(1-0,5(0,90))=0,10/0,55=0,181818$, enquanto a força constante dá $\sqrt{0,10}=0,316228$ e a UDD dá 0,55. A fórmula de Balducci ainda está algebricamente definida para $q_x<1$, mas implica uma sobrevivência extremamente baixa até o meio do ano, seguida de uma sobrevivência condicional muito alta no segundo semestre, porque $q_{x+0,5}=0,5(0,90)=0,45$ é aplicada ao pequeno grupo de sobreviventes. Em $q_x=1$, a força constante tem $\mu=\infty$ e Balducci tem divisão por zero em $s=0$, de modo que ambas as fórmulas falham no limite.

## Erro comum

Um erro comum é usar $(1-q_x)^s$ alegando aplicar UDD ou Balducci, ou usar $1-sq_x$ alegando força constante. Essas expressões coincidem apenas até a primeira ordem em $q_x$. Outro erro é misturar hipóteses dentro de um mesmo cálculo, por exemplo, calcular a sobrevivência fracionária com força constante e depois usar a fórmula de força da UDD $q_x/(1-sq_x)$ para a integração do seguro; as duas frações pertencem a curvas de sobrevivência diferentes e não podem ser combinadas de forma consistente.

## Conceitos relacionados

Esta aula baseia-se em Distribuição uniforme das mortes como hipótese de idade fracionária e em Força de mortalidade e integração da taxa de risco. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
