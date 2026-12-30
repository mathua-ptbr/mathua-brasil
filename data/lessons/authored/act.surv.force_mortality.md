# Força de mortalidade e integração do risco

A força de mortalidade traduz uma função de sobrevivência em uma taxa de risco instantânea, medindo a taxa de morte por pessoa viva em idade exata $y$. É a linguagem natural para modelos em tempo contínuo, para compor riscos de várias causas e para conectar probabilidades de sobrevivência por meio da integração de uma função de risco. Toda distribuição de sobrevivência contínua determina uma única força, e, reciprocamente, um risco não negativo com integral divergente determina uma única lei de sobrevivência.

## Força de mortalidade a partir da função de sobrevivência

Para uma função de sobrevivência diferenciável $S$, a força de mortalidade na idade $y$ é $\mu(y)=-S'(y)/S(y)=-\frac{d}{dy}\ln S(y)$. Em um intervalo curto $[y,y+dy]$, um indivíduo vivo tem probabilidade condicional de morte $\mu(y)\,dy+o(dy)$, de modo que $\mu$ é uma taxa com unidades de anos inversos. Se $S(y)=((\omega-y)/\omega)^\alpha$ em $0\le y<\omega$, então $S'(y)=-\alpha(\omega-y)^{\alpha-1}/\omega^\alpha$ e, dividindo por $-S(y)$, obtém-se $\mu(y)=\alpha/(\omega-y)$. A força cresce com a idade, tende ao infinito quando $y\to\omega$ e se reduz a $1/(\omega-y)$ para a lei de De Moivre.

## Integrando o risco para recuperar a sobrevivência

O risco acumulado $H(x)=\int_0^x\mu(y)\,dy$ acumula o risco instantâneo do nascimento até a idade $x$, e a sobrevivência é recuperada por $S(x)=\exp(-H(x))$. Para um modelo de intervalo com $\mu(y)=a+by$ e $b\ge0$, o risco acumulado da idade $x$ até $x+t$ é $\int_x^{x+t}(a+by)\,dy=at+b(xt+t^2/2)$. Assim, $\Pr(T_x>t)=\exp(-(at+b(xt+t^2/2)))$. Esse risco linear aditivo é um caso tratável de uma força do tipo Gompertz com uma componente de fundo constante, e mostra como integrar uma taxa ao longo de um intervalo produz uma probabilidade de sobrevivência adimensional somente após a multiplicação por anos.

## Relacionando força constante à sobrevivência anual

Uma força constante $\mu$ ao longo do tempo produz sobrevivência exponencial $S(t)=e^{-\mu t}$ e sobrevivência ${}_t p_x=e^{-\mu t}$, independentemente da idade inicial. Quando apenas uma probabilidade de sobrevivência anual ou de $t$ anos $p$ está disponível, inverter a relação exponencial fornece $\mu=-\ln(p)/t$ se a hipótese de força constante nesse período for defensável. Por exemplo, morrer em um ano com probabilidade $q_x$ implica $p_x=1-q_x$ e $\mu=-\ln(1-q_x)$. A aproximação $\mu\approx q_x+q_x^2/2$ revela por que $\mu$ excede ligeiramente a probabilidade anual de morte para $q_x$ moderados.

## Definição e notação

Para uma função de sobrevivência $S$ continuamente diferenciável e positiva em um intervalo $I$, a força de mortalidade é $\mu(y)=-\frac{d}{dy}\ln S(y)$ em $I$. Ela é não negativa, tem unidades de tempo inverso e satisfaz $S(y)=\exp(-\int_{y_0}^y \mu(u)\,du)$ quando $S(y_0)=1$ em um ponto de referência. A probabilidade condicional de sobreviver da idade $x$ até $x+t$ é $\exp(-\int_x^{x+t}\mu(u)\,du)$, o que exige que a integral seja finita no intervalo considerado.

## Hipóteses e escopo

- A função de sobrevivência é positiva e diferenciável no intervalo de idades em que a força é avaliada.
- O risco é não negativo; valores negativos fariam a sobrevivência aumentar com a idade e violariam o significado da mortalidade.
- Recuperar a sobrevivência a partir de um risco usa o valor de fronteira $S(0)=1$ ou uma probabilidade de sobrevivência conhecida na idade inicial.
- A inversão de força constante $\mu=-\ln(p)/t$ supõe que o risco é constante ao longo de todo o intervalo de comprimento $t$, e não apenas em média.

## Dedução

Diferenciando o logaritmo de $S$, obtém-se $\frac{d}{dy}\ln S(y)=S'(y)/S(y)=-\mu(y)$. Integrando de 0 a $x$, resulta $\ln S(x)-\ln S(0)=-\int_0^x\mu(u)\,du$, e $S(0)=1$ fornece $S(x)=e^{-\int_0^x\mu(u)\,du}$. Para a sobrevivência condicional de $x$ até $x+t$, divide-se $S(x+t)$ por $S(x)$, de modo que o expoente é o negativo de $\int_x^{x+t}\mu(u)\,du$. Com $\mu(u)=a+bu$, calcular a integral definida fornece diretamente $at+b(xt+t^2/2)$. Para força constante, integrar $\mu$ ao longo de $t$ anos dá $\mu t$ e $p=e^{-\mu t}$, logo $\ln p=-\mu t$ e $\mu=-\ln(p)/t$.

## Exemplo resolvido

Considere a lei de sobrevivência de potência $S(y)=((100-y)/100)^2$. Na idade $x=60$, a força é $\mu(60)=2/(100-60)=0,05$ por ano. A probabilidade de sobreviver de 60 a 70 é $S(70)/S(60)=(30/100)^2/(40/100)^2=(0,3/0,4)^2=0,5625$. Agora considere o risco linear $\mu(y)=0,01+0,0005y$. Da idade 40 a 60, o risco acumulado é $0,01(20)+0,0005(60^2-40^2)/2=0,20+0,50=0,70$, de modo que ${}_{20}p_{40}=e^{-0,70}=0,496585$. Por fim, se uma força constante fornece $p=0,90$ ao longo de um ano, então $\mu=-\ln(0,90)=0,105361$ por ano.

## Contraexemplo

Se a função de sobrevivência não for positiva no intervalo, a derivada logarítmica falha: em uma idade limite $\omega$ em que $S(\omega)=0$ e $\mu(y)=\alpha/(\omega-y)$ tende ao infinito, a força é indefinida em $\omega$, ainda que as probabilidades de sobrevivência estritamente abaixo de $\omega$ estejam bem definidas. Outra falha ocorre quando $\mu$ varia com a idade, mas o estudante usa uma única fórmula de força constante ao longo de um período longo. Suponha $\mu(50)=0,02$ e $\mu(70)=0,08$; aplicar $\mu=-\ln({}_{20}p_{50})/20$ retorna apenas um risco médio, e não a força na idade 50 ou 70. A identidade é válida para recuperar a sobrevivência a partir de $\mu$, mas não para recuperar um $\mu$ não constante a partir de um único valor de sobrevivência em um extremo.

## Erro comum

Um erro comum é igualar a força de mortalidade à probabilidade de morte em um ano, escrevendo $\mu_x=q_x$. Elas coincidem apenas em primeira ordem para $q_x$ muito pequenos: para $q_x=0,20$, o valor com força constante é $\mu=-\ln(0,80)=0,223144$, enquanto $q_x=0,20$ subestima a taxa instantânea. Outro erro é integrar $\mu(x)$ ao longo de $t$ em vez de $\mu(x+s)$ em $s\in[0,t]$, o que mantém silenciosamente o risco fixo na idade inicial e subestima ou superestima a sobrevivência sempre que a mortalidade é crescente.

## Conceitos relacionados

Esta aula se baseia em Variável aleatória de tempo de vida futuro e probabilidades de sobrevivência e em A taxa de risco. Ela fornece a base para as hipóteses de força constante e de idade fracionária de Balducci, as leis de mortalidade de Gompertz e Makeham, o valor presente do seguro de vida inteira e os modelos de múltiplos decrementos e decrementos únicos associados.
