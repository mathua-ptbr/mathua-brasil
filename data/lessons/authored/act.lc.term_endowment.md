# Seguro temporário, dotal puro e seguro dotal

O seguro temporário cobre apenas o falecimento dentro de um número especificado de anos, enquanto um dotal puro paga somente se o segurado sobreviver até o fim do prazo. Combinando os dois, obtém-se o seguro dotal, que paga no que ocorrer primeiro entre o falecimento e o vencimento. Esses três contratos isolam as componentes de mortalidade e de sobrevivência do seguro de vida e permitem que os atuários precifiquem proteção temporária, veículos de poupança e combinações.

## Seguro temporário como benefício por morte descontado

Um seguro temporário de $n$ anos sobre uma vida com idade $x$ paga uma unidade no fim do ano do falecimento se este ocorrer dentro de $n$ anos, de modo que seu valor presente é $Z=v^{K_x+1}\mathbf{1}_{K_x<n}$ e seu valor presente atuarial é $A^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^{k+1}\,{}_k p_x\,q_{x+k}$. Sob sobrevivência anual constante $p$ e $q=1-p$, essa soma geométrica finita é $qv\,\frac{1-(pv)^n}{1-pv}$. O valor do temporário aumenta com $n$ e com $q$, e diminui à medida que a taxa de juros sobe, porque os sinistros são descontados com mais intensidade.

## Valor presente do dotal puro

Um dotal puro de prazo $n$ paga uma unidade no tempo $n$ somente se a vida sobreviver, de modo que seu valor presente é $v^n\mathbf{1}_{T_x>n}$ e sua esperança é $A_{x:\overline{n}|}^{\,1}=\mathrm{E}[v^n\mathbf{1}_{K_x\ge n}]=v^n\,{}_n p_x$. Sob sobrevivência constante, isso é $(pv)^n$. O símbolo costuma ser escrito ${}_n E_x$. Diferentemente do seguro temporário, o dotal puro aumenta com a sobrevivência e não é afetado pelo momento dos falecimentos antes de $n$; trata-se essencialmente de um título de cupom zero com a probabilidade de sobrevivência associada.

## Seguro dotal combinando temporário e dotal puro

Um seguro dotal de $n$ anos paga uma unidade no fim do ano do falecimento se este ocorrer dentro de $n$ anos e, caso contrário, paga uma unidade no vencimento se a vida sobreviver $n$ anos. Particionando os resultados, $A_{x:\overline{n}|}=A^1_{x:\overline{n}|}+A_{x:\overline{n}|}^{\,1}=A^1_{x:\overline{n}|}+v^n{}_n p_x$. O seguro dotal combina proteção temporária decrescente com poupança de dotal puro crescente, de modo que seu valor fica entre o valor do temporário e um. Sob sobrevivência constante, ele é igual a $qv(1-(pv)^n)/(1-pv)+(pv)^n$, que tende a um quando $n\to\infty$ se $p>0$, e o contrato se torna um seguro de vida inteira diferido.

## Definição e notação

Para uma vida com idade $x$ e prazo inteiro $n\ge1$, o valor presente do seguro temporário de $n$ anos é $A^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^{k+1}{}_k p_x q_{x+k}$, o dotal puro de $n$ anos é $A_{x:\overline{n}|}^{\,1}=v^n{}_n p_x$, e o seguro dotal de $n$ anos é $A_{x:\overline{n}|}=A^1_{x:\overline{n}|}+A_{x:\overline{n}|}^{\,1}$. A notação do dotal puro $v^n{}_n p_x$ exige que $n$ seja um inteiro não negativo e $i>-1$, para que $v=1/(1+i)$ esteja definido e seja positivo.

## Hipóteses e escopo

- O seguro temporário paga no fim do ano da apólice em que ocorre o falecimento e não paga nada se o falecimento ocorrer após o ano $n$.
- Um dotal puro paga uma quantia única no tempo exato $n$ somente quando o segurado está vivo nesse momento, sem benefício por morte anterior.
- O seguro dotal divide o benefício entre falecimento dentro do prazo e sobrevivência ao vencimento, sem sobreposição.
- Para as formas fechadas, a sobrevivência anual $p$ é constante e $0\le p<1$, com $v=1/(1+i)$ e $i>-1$.

## Dedução

Particione os eventos de tempo de vida discreto em $K_x=k$ para $k=0,\dots,n-1$ e $K_x\ge n$. Nos primeiros eventos, o seguro temporário paga $v^{k+1}$; somando essas contribuições, obtém-se $A^1_{x:\overline{n}|}=\sum_{k=0}^{n-1}v^{k+1}{}_k p_x q_{x+k}$. Sob sobrevivência constante, ${}_k p_x=p^k$, de modo que a soma é $qv\sum_{k=0}^{n-1}(pv)^k=qv(1-(pv)^n)/(1-pv)$. No evento de sobrevivência, o dotal puro paga $v^n$ com probabilidade ${}_n p_x=p^n$, resultando em $(pv)^n$. Somando as esperanças dos eventos disjuntos, obtém-se o valor do seguro dotal.

## Exemplo resolvido

Sejam $p=0.9$, $i=0.05$ e $n=5$. Então $v=20/21=0.952381$ e $pv=6/7=0.857143$. O valor do seguro temporário é $A^1_{x:\overline{5}|}=0.1(0.952381)(1-(0.857143)^5)/(1-0.857143)$. Como $(6/7)^5=0.462664$, isso é igual a $0.095238(0.537336)/0.142857=0.358224$. O dotal puro é ${}_5 E_x=(6/7)^5=0.462664$. Portanto, o seguro dotal de cinco anos é $0.358224+0.462664=0.820888$. Como verificação, os valores somam menos que um e excedem o valor do temporário pelo pagamento de sobrevivência.

## Contraexemplo

Um erro comum é aplicar a fórmula do temporário a uma apólice de vida inteira ou permitir que $n$ seja não inteiro sem definir a temporização fracionária. Mais fundamentalmente, a decomposição $A_{x:\overline{n}|}=A^1_{x:\overline{n}|}+A_{x:\overline{n}|}^{\,1}$ falha se um contrato dotal pagar tanto um benefício por morte quanto um benefício de vencimento no mesmo evento, por exemplo, uma cláusula de devolução de prêmios. Ela também falha para um contrato em que o benefício por morte é pago no momento do falecimento e o benefício de vencimento é pago no fim do ano, porque as duas componentes usam então convenções diferentes de temporização de desconto. A aditividade algébrica depende de os eventos serem disjuntos e de cada um pagar exatamente uma vez.

## Erro comum

Os estudantes frequentemente confundem um dotal puro com um seguro dotal. O dotal puro paga apenas na sobrevivência até $n$ e tem valor $v^n{}_n p_x$, enquanto o seguro dotal também paga em caso de falecimento dentro de $n$ e é estritamente maior. Outro erro frequente é escrever o seguro temporário como $A_x(1-p^n)$ ou descontar o dotal puro sem multiplicar pela probabilidade de sobrevivência. Para $p=0.9$, $i=0.05$, $n=5$, $v^5=0.783526$ é muito maior que $(pv)^5=0.462664$, porque o primeiro omite a probabilidade de viver cinco anos.

## Conceitos relacionados

Esta aula se baseia em Valor presente do seguro de vida inteira. Ela fornece a base para Variância do valor presente do seguro e regra dos momentos e Modelos de múltiplos decrementos e decrementos únicos associados.
