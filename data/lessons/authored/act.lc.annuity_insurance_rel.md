# Identidade anuidade-seguro e anuidades contínuas

Os valores de anuidade e de seguro são duas visões do mesmo processo de sobrevivência e desconto. A identidade anuidade-seguro conecta-os por meio da taxa de desconto $d$ no tempo discreto ou da força de juros $\delta$ no tempo contínuo. Ela permite aos atuários converter entre fluxos de benefícios e de renda, conferir tabelas numéricas e precificar contratos cujos fluxos de caixa misturam pagamentos por sobrevivência e benefícios por morte.

## Relação discreta anuidade-seguro

No tempo discreto, a identidade $A_x=1-d\ddot a_x$ decorre de $1-v^{K_x+1}=d\,\ddot a_{\overline{K_x+1}|}$ e da tomada de esperanças. Reorganizando, obtém-se $\ddot a_x=(1-A_x)/d$ com $d=i/(1+i)$. Para uma apólice em que $\ddot a_x=12$ e $i=0.06$, $d=0.06/1.06=0.056604$, logo $A_x=1-(0.056604)(12)=0.320755$. Reciprocamente, se $A_x=0.35$ e $i=0.06$, então $\ddot a_x=(1-0.35)/0.056604=11.483333$. A identidade é exata para contratos de vida inteira com benefícios nivelados e pagamentos no início de cada ano.

## Identidade contínua anuidade-seguro

No tempo contínuo, a força de juros é $\delta=\ln(1+i)$, e o seguro de vida inteira contínuo $\bar A_x$ e a anuidade contínua $\bar a_x$ satisfazem $\bar A_x=1-\delta\bar a_x$. A anuidade contínua paga à taxa de uma unidade por ano enquanto o segurado estiver vivo, e o seguro paga uma unidade no momento da morte, de modo que o desconto usa $e^{-\delta t}$ em vez de $v^t$. Para $\bar a_x=12$ e $i=0.06$, $\delta=0.058269$, o que dá $\bar A_x=1-0.058269(12)=0.300773$. A identidade contínua é o limite da identidade discreta quando a frequência de pagamento aumenta, com $d^{(m)}\to\delta$ e $A^{(m)}\to\bar A$.

## Recuperando a anuidade antecipada a partir do seguro e do desconto

Reorganizando a identidade, recupera-se a anuidade antecipada ou a anuidade contínua a partir de um valor de seguro e do fator de desconto: $\ddot a_x=(1-A_x)/d$ e $\bar a_x=(1-\bar A_x)/\delta$. Com $A_x=0.35$ e $i=0.06$, $d=0.056604$ e $\ddot a_x=0.65/0.056604=11.483333$. Com $\bar A_x=0.300773$ e $\delta=\ln(1.06)=0.058269$ para a mesma taxa de juros, $\bar a_x=(1-0.300773)/0.058269=12.0000$, o que coincide com o valor original da anuidade contínua. Em ambos os casos, o denominador é a taxa de desconto correspondente ($d$ no discreto ou $\delta$ no contínuo), e não a taxa de juros efetiva $i$.

## Definição e notação

Para uma vida de idade $x$ com valor presente do seguro de vida inteira $A_x$ e anuidade antecipada de vida inteira $\ddot a_x$, a identidade discreta anuidade-seguro é $A_x+d\ddot a_x=1$ com taxa de desconto $d=i/(1+i)$ e $v=1/(1+i)$. Equivalentemente, $A_x=1-d\ddot a_x$ e $\ddot a_x=(1-A_x)/d$. No tempo contínuo, com força de juros $\delta=\ln(1+i)$, a identidade é $\bar A_x+\delta\bar a_x=1$. Ambas as identidades exigem $i>-1$ para que $d$ e $\delta$ estejam definidos, e aplicam-se a contratos de vida inteira com benefícios unitários e pagamentos nivelados.

## Hipóteses e escopo

- O seguro e a anuidade compartilham a mesma lei de mortalidade e a mesma taxa de juros constante.
- A anuidade discreta paga no início de cada ano enquanto o segurado estiver vivo, e o seguro paga no fim do ano da morte.
- A identidade contínua usa uma força de juros constante $\delta=\ln(1+i)$ e um benefício contínuo pago no momento da morte.
- Os benefícios e os pagamentos da anuidade são valores unitários nivelados; multiplicar ambos os lados por um valor de face ou nível de pagamento comum preserva a identidade.

## Dedução

No tempo discreto, expanda a anuidade antecipada finita ao longo dos anos efetivamente vividos: $\ddot a_{\overline{K_x+1}|}=1+v+\dots+v^{K_x}$. Multiplicando por $d=1-v$, obtém-se, por telescopagem, $d\ddot a_{\overline{K_x+1}|}=1-v^{K_x+1}$. Tomando esperanças, obtém-se $d\ddot a_x=1-A_x$, pois $\mathrm{E}[\ddot a_{\overline{K_x+1}|}]=\ddot a_x$ pela identidade da soma de sobrevivência. No tempo contínuo, a identidade determinística $1-e^{-\delta T}=\delta\int_0^T e^{-\delta t}\,dt$ vale para todo tempo de morte realizado $T$; tomando esperanças sobre $T=T_x$, obtém-se $1-\bar A_x=\delta\bar a_x$.

## Exemplo resolvido

Suponha que uma anuidade antecipada de vida inteira sobre uma vida de idade $x$ tenha valor $\ddot a_x=12$ e que a taxa de juros efetiva anual seja $i=0.06$. Então $d=0.06/1.06=0.056604$ e a identidade dá $A_x=1-(0.056604)(12)=1-0.679245=0.320755$. Para o mesmo valor de anuidade no tempo contínuo, $\delta=\ln(1.06)=0.058269$, logo $\bar A_x=1-0.058269(12)=1-0.699227=0.300773$. Observe que $\bar A_x<A_x$ porque o benefício por morte contínuo é pago antes do fim do ano, de modo que se aplica menos desconto. Invertendo a relação discreta com $A_x=0.35$, obtém-se $\ddot a_x=0.65/0.056604=11.483333$.

## Contraexemplo

Usar $A_x=1-i\ddot a_x$ em vez de $1-d\ddot a_x$ é um erro clássico. Com $i=0.06$ em vez de $d=0.056604$ e $\ddot a_x=12$, o cálculo errado dá $A_x=0.28$ em vez de 0.320755, uma subestimação relevante do valor do seguro. Outra falha é misturar convenções: aplicar a identidade contínua com $i$ no lugar de $\delta$ dá novamente $1-0.06(12)=0.28$. Por fim, a identidade não vale para seguros temporários, a menos que a anuidade também seja truncada ao prazo e o benefício seja ajustado adequadamente, pois $1-v^{K+1}\mathbf{1}_{K<n}$ inclui a componente de dotal puro para os sobreviventes além de $n$.

## Erro comum

Os estudantes frequentemente substituem a taxa de juros nominal $i$ pela taxa de desconto $d=i/(1+i)$ ou pela força $\delta=\ln(1+i)$. Com $i=0.06$, os três valores são 0.06, 0.056604 e 0.058269, e usar o errado altera o valor implícito do seguro em vários por cento. Outro deslize comum é tratar $A_x$ e $\ddot a_x$ como aplicáveis a qualquer prazo; para contratos temporários, a relação correta envolve $\ddot a_{x:\overline{n}|}$ e tanto o seguro temporário quanto o dotal puro, e não apenas a identidade de vida inteira.

## Conceitos relacionados

Esta aula baseia-se em Anuidades de vida antecipadas e anuidades postecipadas. Ela fornece a base para Anuidades pagáveis mensalmente e m-thly e Woolhouse e Princípio da equivalência e prêmios puros nivelados.
