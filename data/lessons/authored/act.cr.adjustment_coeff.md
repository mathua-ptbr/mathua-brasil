# Condição de lucro líquido e coeficiente de ajustamento de Lundberg

O coeficiente de ajustamento de Lundberg mede a taxa de decaimento exponencial da probabilidade de ruína no modelo de risco clássico. Ele é definido como a solução positiva da equação de Lundberg, que iguala a função geradora de momentos dos sinistros ao termo de deriva do prêmio. Para sinistros exponenciais, ele tem uma forma fechada simples em termos da média e do carregamento de segurança, e é o ingrediente-chave na desigualdade de Lundberg e na aproximação de Cramér-Lundberg.

## Coeficiente de ajustamento para sinistros exponenciais

Sejam os sinistros com função geradora de momentos $M_X(r)=\mathrm{E}[e^{rX}]$, finita para $r$ em algum intervalo que contém zero até um ponto extremo direito. A equação de Lundberg é $\lambda M_X(R)=\lambda+cR$, ou equivalentemente $M_X(R)=1+(c/\lambda)R$, e sua solução positiva $R$ é o coeficiente de ajustamento sob a condição de lucro líquido $c>\lambda\mu$. Para sinistros exponenciais com média $\mu$, $M_X(r)=1/(1-\mu r)$ para $r<1/\mu$. Substituindo $M_X(R)=1/(1-\mu R)$ e $c=(1+\theta)\lambda\mu$, obtém-se $R=\theta/((1+\theta)\mu)$. Com $\mu=1.000$ e $\theta=0,20$, $R=0,20/(1,2\cdot1.000)=1/6.000=0,000166667$.

## Função geradora de momentos no coeficiente de ajustamento

A função geradora de momentos de uma severidade exponencial com média $\mu$ é $M_X(r)=1/(1-\mu r)$ para $r<1/\mu$, e pode ser calculada em qualquer $R$ admissível abaixo dessa singularidade. Com $\mu=1.000$ e $R=0,0005$, $\mu R=0,5$ e $M_X(R)=1/(1-0,5)=2,0$. No coeficiente de ajustamento $R=\theta/((1+\theta)\mu)$, $\mu R=\theta/(1+\theta)<1$, logo $M_X(R)=1/(1-\theta/(1+\theta))=1+\theta$. A equação de Lundberg então se escreve $1+\theta=1+\theta$, confirmando que a forma fechada de $R$ é consistente com a função geradora de momentos.

## Carregamento de segurança para um coeficiente de ajustamento desejado

Para atingir um coeficiente de ajustamento desejado $R$ para sinistros exponenciais, inverta $R=\theta/((1+\theta)\mu)$. Seja $t=\mu R$; então $t=\theta/(1+\theta)$, logo $\theta=t/(1-t)$, desde que $0<t<1$. Com $\mu=1.000$ e alvo $R=0,0005$, $t=1.000(0,0005)=0,5$ e $\theta=0,5/(1-0,5)=1,0$, um carregamento de 100 por cento. À medida que $t$ se aproxima de um, o carregamento necessário cresce sem limite, refletindo o fato de que coeficientes de ajustamento muito grandes exigem margens de segurança elevadas.

## Definição e notação

O coeficiente de ajustamento de Lundberg $R>0$ é a raiz positiva de $\lambda M_X(R)=\lambda+cR$, onde $M_X(r)=\mathrm{E}[e^{rX}]$ é a função geradora de momentos da severidade dos sinistros, $\lambda$ é a taxa de chegada de sinistros de Poisson, $c$ é a taxa de prêmio e $M_X$ é finita em $R$. Sob a condição de lucro líquido $c>\lambda\mu$, existe uma única raiz positiva antes do ponto extremo direito de $M_X$. Para sinistros exponenciais com média $\mu>0$ e carregamento de segurança $\theta>0$, $R=\theta/((1+\theta)\mu)$. A função geradora de momentos em $R$ deve satisfazer $\mu R<1$ para sinistros exponenciais. O carregamento necessário para atingir um $R$ desejado é $\theta=\mu R/(1-\mu R)$ quando $0<\mu R<1$.

## Hipóteses e escopo

- Os sinistros seguem o modelo de Cramér-Lundberg com chegadas de Poisson, severidade i.i.d. e taxa de prêmio $c$, com a condição de lucro líquido $c>\lambda\mu$.
- A função geradora de momentos da severidade existe e é finita em uma vizinhança do coeficiente de ajustamento $R$; caudas pesadas sem momentos exponenciais podem não ter $R$ finito.
- A taxa de prêmio na equação de Lundberg é o lado direito $c=\lambda+cR$; equivalentemente $c=(1+\theta)\lambda\mu$ ao usar o carregamento de segurança.
- Para severidade exponencial, $R$ deve estar abaixo da singularidade $1/\mu$, de modo que $M_X(R)=1/(1-\mu R)$ seja finita e positiva.

## Dedução

Defina $g(r)=\lambda M_X(r)-\lambda-cr$. Em $r=0$, $g(0)=0$ e $g'(0)=\lambda\mu-c=-\theta\lambda\mu<0$ sob a condição de lucro líquido. Para $r$ positivo pequeno, $g(r)<0$. À medida que $r$ se aproxima do ponto extremo direito da função geradora de momentos, $M_X(r)$ torna-se infinita para distribuições com caudas exponenciais, como exponencial, gama ou Weibull com forma maior que um, de modo que $g(r)\to\infty$. A convexidade de $M_X$ garante no máximo uma raiz positiva adicional, logo existe exatamente um $R>0$ com $g(R)=0$. Para sinistros exponenciais, substitua $M_X(R)=1/(1-\mu R)$ e $c=(1+\theta)\lambda\mu$: $\lambda/(1-\mu R)=\lambda+(1+\theta)\lambda\mu R$. Divida por $\lambda$: $1=(1-\mu R)(1+(1+\theta)\mu R)=1+\theta\mu R-(1+\theta)\mu^2R^2$, logo, para $R>0$, $(1+\theta)\mu R=\theta$ e $R=\theta/((1+\theta)\mu)$.

## Exemplo resolvido

Tome sinistros exponenciais com média $\mu=1.000$ e carregamento de segurança $\theta=0,20$. Então $R=0,20/((1,20)(1.000))=0,20/1.200=0,000166667=1/6.000$. Se, em vez disso, $R=0,0005$ e $\mu=1.000$, a função geradora de momentos em $R$ é $M_X(0,0005)=1/(1-0,5)=2,0$. O carregamento de segurança necessário para esse $R$ é obtido de $t=\mu R=0,5$ e $\theta=t/(1-t)=0,5/0,5=1,0$, ou 100 por cento. Como verificação, substituindo $\theta=1,0$ e $\mu=1.000$ em $R=\theta/((1+\theta)\mu)=1/(2.000)=0,0005$, retorna-se ao alvo.

## Contraexemplo

Se os sinistros têm distribuição de Pareto de cauda pesada com índice de cauda $\alpha\le1$, a função geradora de momentos é infinita para todo $r>0$, logo não existe coeficiente de ajustamento finito e a equação de Lundberg não tem solução positiva. Mesmo quando existem momentos exponenciais, um carregamento de prêmio insuficiente pode fazer com que a equação não tenha raiz positiva: em $\theta\le0$, $g'(0)\ge0$ e a condição de lucro líquido falha, logo não há $R>0$ que resolva a equação. Outra falha é usar a fórmula exponencial $R=\theta/((1+\theta)\mu)$ para sinistros não exponenciais; por exemplo, se a severidade é determinística em $\mu$, a equação verdadeira é $e^{R\mu}=1+(1+\theta)\mu R$, que fornece um $R$ diferente da fórmula exponencial porque o denominador $1-\mu R$ está ausente.

## Erro comum

Um erro comum é inverter a expressão do carregamento de segurança, escrevendo $R=(1+\theta)\mu/\theta$ ou $R=\theta\mu/(1+\theta)$. A análise dimensional ajuda: $R$ tem unidades de moeda inversa, e $\theta/((1+\theta)\mu)$ tem essa unidade, enquanto as alternativas têm unidades de moeda. Outro erro é calcular $M_X(R)$ em um valor com $\mu R\ge1$ para sinistros exponenciais, onde $1/(1-\mu R)$ se torna zero ou negativo e não é uma função geradora de momentos válida. Por fim, os estudantes às vezes omitem o fator $(1+\theta)$ em $c=\lambda(1+\theta)\mu$ ao deduzir $R$, obtendo $\theta/\mu$ em vez disso.

## Conceitos relacionados

Esta aula se baseia no processo de excedente clássico de Cramér-Lundberg. Ela fornece a base para a desigualdade de Lundberg e a ruína exponencial exata.
