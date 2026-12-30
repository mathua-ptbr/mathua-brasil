# Seguros e rendas vitalícias crescentes e decrescentes

Muitos contratos de seguro de vida e de renda vitalícia têm benefícios que variam com a duração, como o seguro temporário crescente atrelado à inflação ou o seguro temporário decrescente que acompanha o saldo decrescente de um financiamento imobiliário. Benefícios variáveis são tratados ponderando-se o valor presente em cada duração pelo valor do benefício, o que transforma somas geométricas de sobrevivência em derivadas da série geométrica.

## Valor presente do seguro de vida inteira crescente

Um seguro de vida inteira crescente paga $k+1$ no final do ano de apólice $k+1$ se a morte ocorrer nesse ano, de modo que seu valor presente é $\sum_{k=0}^\infty (k+1)v^{k+1}\mathbf{1}_{K_x=k}$ e seu valor presente atuarial é $(IA)_x=\sum_{k=0}^\infty(k+1)v^{k+1}{}_k p_x q_{x+k}$. Sob sobrevivência constante $p$ e $q=1-p$, isso é $qv\sum_{k=0}^\infty(k+1)(pv)^k=qv/(1-pv)^2$ usando a derivada da soma geométrica. Para $p=0,9$ e $i=0,05$, $pv=6/7$, $qv=2/21$, logo $(IA)_x=(2/21)/(1/7)^2=98/21=4,666667$.

## Valor presente da renda vitalícia antecipada crescente

Uma renda vitalícia antecipada de vida inteira crescente paga $k+1$ no início do ano $k+1$ para $k=0,1,2,\dots$ enquanto a vida sobreviver. Seu valor presente é $\sum_{k=0}^{K_x}(k+1)v^k$ e seu valor presente atuarial é $(I\ddot a)_x=\sum_{k=0}^\infty(k+1)v^k{}_k p_x$. Sob sobrevivência constante, isso é $\sum(k+1)(pv)^k=1/(1-pv)^2$. Para $p=0,9$, $i=0,05$, $(I\ddot a)_x=49$. Observe que $(I\ddot a)_x=(IA)_x/(qv)$ sob sobrevivência constante; essa razão é o inverso da probabilidade de morte descontada no primeiro ano.

## Valor presente do seguro temporário decrescente

O seguro temporário decrescente de prazo $n$ paga $n-k$ no final do ano $k+1$ para $k=0,\dots,n-1$, logo $(DA)^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}(n-k)v^{k+1}{}_k p_x q_{x+k}$. Sob sobrevivência constante, seja $r=pv$. A soma ponderada $\sum_{k=0}^{n-1}(n-k)r^k$ é igual a $(n-(n+1)r+r^{n+1})/(1-r)^2$, logo $(DA)^1_{x:\overline{n}|}=qv\,[n-(n+1)r+r^{n+1}]/(1-r)^2$. Com $p=0,9$, $i=0,05$ e $n=5$, o colchete é $5-6(6/7)+(6/7)^6=0,253710$, dividido por $(1/7)^2=1/49$ dá 12,431794, e multiplicando por $qv=2/21$ obtém-se 1,183991.

## Definição e notação

Para uma vida com idade $x$ e sobrevivência anual constante $p$ com $q=1-p$ e $v=1/(1+i)$, o seguro de vida inteira crescente é $(IA)_x=\sum_{k=0}^\infty(k+1)v^{k+1}{}_k p_x q_{x+k}$, a renda vitalícia antecipada de vida inteira crescente é $(I\ddot a)_x=\sum_{k=0}^\infty(k+1)v^k{}_k p_x$, e o seguro temporário decrescente de $n$ anos é $(DA)^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}(n-k)v^{k+1}{}_k p_x q_{x+k}$. As formas fechadas exigem $0\le p<1$, $i>-1$ e $pv<1$; o seguro temporário decrescente exige um prazo inteiro $n\ge1$.

## Hipóteses e escopo

- Os valores dos benefícios variam segundo um cronograma determinístico conhecido, tipicamente uma unidade por ano de apólice.
- Os benefícios do seguro de vida inteira crescente e da renda vitalícia continuam por toda a vida enquanto a vida sobreviver.
- O seguro temporário decrescente paga $n-k$ no ano $k+1$ e nada após o ano $n$.
- As formas fechadas sob sobrevivência constante exigem que a mortalidade seja a mesma a cada ano e que os juros sejam constantes.

## Dedução

Comece por $\sum_{k=0}^\infty r^k=1/(1-r)$ para $|r|<1$. Derivando em relação a $r$ obtém-se $\sum_{k=0}^\infty k r^{k-1}=1/(1-r)^2$, e multiplicando por $r$ obtém-se $\sum_{k=0}^\infty k r^k=r/(1-r)^2$; somando $\sum r^k$ chega-se a $\sum_{k=0}^\infty(k+1)r^k=1/(1-r)^2$. Substituindo $r=pv$ e multiplicando por $qv$ obtém-se $(IA)_x=qv/(1-pv)^2$, enquanto os pesos de sobrevivência descontados $v^k p^k=r^k$ dão $(I\ddot a)_x=1/(1-r)^2$. Para a soma finita decrescente, subtraia $r$ vezes a soma dela mesma ou use a fórmula aritmético-geométrica finita para obter $\sum_{k=0}^{n-1}(n-k)r^k=(n-(n+1)r+r^{n+1})/(1-r)^2$; multiplicando por $qv$ obtém-se o valor do seguro temporário decrescente.

## Exemplo resolvido

Seja $p=0,9$, $i=0,05$, logo $v=20/21=0,952381$, $r=pv=6/7=0,857143$, $q=0,1$ e $qv=0,095238$. O valor do seguro de vida inteira crescente é $(IA)_x=0,095238/(1/7)^2=0,095238(49)=4,666667$. A renda vitalícia antecipada crescente é $(I\ddot a)_x=1/(1/7)^2=49,0$. Para um seguro temporário decrescente de cinco anos, $r^6=(6/7)^6=0,396569$, logo $5-6(0,857143)+0,396569=0,253712$; dividindo por $(1/7)^2=1/49$ obtém-se 12,4319 e multiplicando por 0,095238 obtém-se $(DA)^1_{x:\overline{5}|}=1,18399$. O valor do seguro temporário decrescente é muito inferior ao do seguro de vida inteira crescente porque os benefícios cessam após cinco anos e diminuem nesse curto período.

## Contraexemplo

As fórmulas para benefícios crescentes supõem que o cronograma de pagamentos começa em um e aumenta em uma unidade a cada ano, sem limite superior. Se um contrato usa uma taxa de crescimento diferente $g\ne1$, por exemplo pagando $(1+g)^k$, então o fator geométrico passa a ser $pv(1+g)$ e substituir $qv/(1-pv)^2$ fornece o valor errado. Do mesmo modo, se um contrato de seguro temporário decrescente tem um benefício que decresce linearmente até zero em um vencimento com prazo fracionário, a soma finita discreta deve ser ajustada para o ano fracionário; tratar um seguro temporário decrescente de dez anos como se tivesse dez pagamentos anuais completos quando o primeiro pagamento é 9,5 altera a soma ponderada. Por fim, a forma fechada exige $|r|<1$; em $p=1$ e $i=0$, $r=1$ e o denominador se anula.

## Erro comum

Um erro comum é multiplicar o valor de um benefício nivelado pelo benefício médio; por exemplo, calcular $(IA)_x$ como $(n+1)/2$ vezes $A_x$ para o seguro temporário. Como benefícios maiores são pagos mais tarde e descontados com mais peso, o valor ponderado não é o produto das médias. Outro erro é derivar ou somar com o índice errado: escrever $\sum k p^k$ em vez de $\sum(k+1)p^k$ desloca o benefício em um ano e subestima o seguro crescente pelo valor do seguro nivelado. Na fórmula do seguro temporário decrescente, esquecer de multiplicar a soma finita por $qv$ deixa um valor puro de renda antecipada descontada em vez de um valor presente de benefício por morte.

## Conceitos relacionados

Esta aula se apoia em Rendas vitalícias antecipadas e rendas vitalícias postecipadas. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
