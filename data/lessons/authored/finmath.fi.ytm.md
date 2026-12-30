# Rendimento até o vencimento e taxa interna de retorno

O rendimento até o vencimento é a única taxa de desconto que iguala o valor presente dos fluxos de caixa prometidos de um título ao seu preço de mercado. De modo mais geral, uma taxa interna de retorno resolve a mesma equação de valor presente para um fluxo de caixa arbitrário, o que a torna uma aplicação da busca de raízes unidimensionais.

## Rendimento até o vencimento e taxa interna de retorno: definição e hipóteses

Para um título com preço $P>0$ e fluxos de caixa prometidos $CF_t$ nas datas $t=1,\dots,n$, o rendimento até o vencimento é o número real $y>-1$ que satisfaz
$$P=\sum_{t=1}^{n}\frac{CF_t}{(1+y)^t}.$$
Para um título de cupom zero com valor de face $F$ e vencimento $n$, isso dá $y=(F/P)^{1/n}-1$. Para um título de cupom anual de dois períodos, a equação é uma equação do 2º grau em $x=1+y$. A taxa interna de retorno de um projeto é definida pela mesma equação com $P$ igual ao desembolso inicial e $CF_t$ igual aos fluxos de caixa líquidos posteriores. Uma solução única é garantida quando a sequência de fluxos de caixa tem exatamente uma mudança de sinal, como ocorre com um título comum; múltiplas mudanças de sinal podem produzir múltiplas TIRs reais. O cálculo também pressupõe que os cupons sejam reinvestidos à taxa $y$ até o vencimento.

## Rendimento até o vencimento e taxa interna de retorno: dedução e fórmulas principais

Para um título de cupom zero, elevar ambos os lados de $P(1+y)^n=F$ à potência $1/n$ fornece a forma fechada. Para um título de cupom de dois anos com cupom $C$, escreva
$$P=\frac{C}{1+y}+\frac{C+F}{(1+y)^2}.$$
Multiplicando por $x^2=(1+y)^2$, obtém-se a equação do 2º grau $P x^2-Cx-(C+F)=0$. Sua raiz positiva é
$$x=\frac{C+\sqrt{C^2+4P(C+F)}}{2P},$$
e o rendimento economicamente relevante é $y=x-1>-1$. Para vencimentos mais longos, não existe raiz em forma fechada em geral, de modo que o método de Newton resolve $g(y)=\sum CF_t/(1+y)^t-P=0$ usando a derivada $g'(y)=-\sum t\,CF_t/(1+y)^{t+1}$.

## Rendimento até o vencimento e taxa interna de retorno: exemplo resolvido e casos-limite

Um título de cupom anual de dois anos tem valor de face de 1.000 dólares, taxa de cupom de 5 por cento e preço de 980 dólares. O cupom é de 50 dólares e o segundo fluxo de caixa é de 1.050 dólares. A equação do 2º grau é $980x^2-50x-1050=0$, com raiz positiva
$$x=\frac{50+\sqrt{50^2+4(980)(1050)}}{2(980)}=1.0609$$
e, portanto, $y=(x-1)\times 100=6,09$ por cento. O rendimento supera a taxa de cupom de 5 por cento porque o título foi comprado abaixo do valor de face. Como verificações de casos-limite, um título ao par com $y=c$ retorna exatamente a taxa de cupom, e um título de cupom zero com $P=1000$, $F=1000$ retorna $y=0$.

## Contraexemplo e armadilhas comuns

A afirmação de que todo fluxo de caixa tem uma taxa interna de retorno única é falsa. Considere os fluxos de caixa $(-100,230,-132)$ nos instantes 0, 1, 2. A equação da TIR é $-100+230/(1+y)-132/(1+y)^2=0$, e tanto $y=0,10$ quanto $y=0,20$ a satisfazem: a 10 por cento o valor presente é $-100+209,09-109,09=0$, e a 20 por cento é $-100+191,67-91,67=0$. O padrão tem duas mudanças de sinal, o que viola a condição de mudança única de sinal para unicidade.

### Erro comum

Os estudantes frequentemente citam o rendimento corrente $C/P$ como o rendimento até o vencimento, o que ignora a convergência do preço ao valor de face. Um segundo erro é usar um rendimento anual para descontar pagamentos semestrais sem converter tanto a frequência do cupom quanto a taxa. Um terceiro erro é reportar uma raiz negativa ou arbitrária da equação do 2º grau sem verificar que $1+y>0$ e que a taxa é economicamente significativa.

## Conceitos relacionados

Esta aula amplia a precificação de títulos ao inverter a relação preço-rendimento e se conecta à busca de raízes pelo método de Newton. Ela prepara as medidas de sensibilidade de duration e convexidade, a regra da taxa interna de retorno no orçamento de capital e a calibração baseada em rendimento de modelos de taxa curta.
