# Variável aleatória de perda futura na emissão

A variável aleatória de perda futura na emissão mede o resultado financeiro da seguradora em uma apólice como o valor presente dos benefícios menos o valor presente dos prêmios. Sua esperança é zero quando os prêmios satisfazem o princípio da equivalência, e sua variância quantifica o risco remanescente após a fixação dos prêmios. Os valores realizados dependem do ano de morte, enquanto a distribuição sustenta a análise de risco e os testes de adequação do prêmio.

## Perda realizada na emissão para uma morte no ano n

Para uma apólice de vida inteira com capital segurado $B$, prêmio líquido anual $P$ pagável no início de cada ano enquanto vivo, e morte no final do ano de apólice $n$, a perda realizada na emissão é $L_0=B v^n-P\ddot a_{\overline{n}|}$, onde $\ddot a_{\overline{n}|}=(1-v^n)/d$ é a anuidade certa antecipada para $n$ pagamentos de prêmio. Com $B=100{,}000$, $P=2{,}500$, $i=0.05$, $n=10$ e $v=20/21$, temos $v^{10}=0.613913$, $\ddot a_{\overline{10}|}=(1-0.613913)/(1/21)=8.107823$, logo $L_0=61{,}391.33-20{,}269.56=41{,}121.77$. Uma morte tardia com muitos prêmios pagos ainda pode produzir uma perda positiva se o valor do benefício exceder os prêmios acumulados.

## Perda esperada na emissão e adequação do prêmio

A perda esperada na emissão é $\mathrm{E}[L_0]=B A_x-P\ddot a_x$, onde $A_x$ é o valor do seguro de vida inteira e $\ddot a_x$ a anuidade antecipada de vida inteira para a mesma mortalidade e juros. Sob o princípio da equivalência $P=B A_x/\ddot a_x$, logo $\mathrm{E}[L_0]=0$. Se o prêmio efetivo diferir do prêmio líquido, a esperança é uma deficiência ou um excedente de prêmio. Por exemplo, com $B=100{,}000$, $A_x=0.30$, $\ddot a_x=12$ e $P=2{,}000$, $\mathrm{E}[L_0]=30{,}000-24{,}000=6{,}000$, o que significa que o prêmio está abaixo do prêmio líquido nivelado em 500 por ano e cria uma perda esperada de $6{,}000$ na emissão.

## Variância da perda na emissão para vida inteira

A variável aleatória de perda pode ser escrita em termos do benefício por morte descontado $Z=v^{K_x+1}$. Como $\ddot a_{\overline{K_x+1}|}=(1-Z)/d$, a perda é $L_0=BZ-P(1-Z)/d=(B+P/d)Z-P/d$, uma função afim de $Z$. Portanto $\operatorname{Var}(L_0)=(B+P/d)^2\operatorname{Var}(Z)$ onde $\operatorname{Var}(Z)$ é a variância do valor presente unitário do seguro de vida inteira. Com $B=100{,}000$, $P=2{,}500$, $i=0.05$ e variância unitária $4/81=0.049383$, $B+P/d=100{,}000+2{,}500(21)=152{,}500$, logo $\operatorname{Var}(L_0)=152{,}500^2(4/81)=1{,}148{,}456{,}790$.

## Definição e notação

A variável aleatória de perda futura na emissão para uma apólice com benefício por morte $B$ e prêmio anual $P$ é $L_0=Bv^{K_x+1}-P\ddot a_{\overline{K_x+1}|}$, onde $K_x$ é o tempo de vida futuro discreto e $\ddot a_{\overline{k}|}=(1-v^k)/d$ para $k\ge1$ com $\ddot a_{\overline{0}|}=0$. Sua esperança é $\mathrm{E}[L_0]=B A_x-P\ddot a_x$ para prêmios de vida inteira, e sua variância é definida quando o segundo momento do valor presente do benefício é finito. Para uma morte no final do ano $n$, o valor realizado é $L_0(n)=Bv^n-P(1-v^n)/d$.

## Hipóteses e escopo

- A mortalidade e os juros são determinísticos no modelo, e o único evento aleatório é o tempo de vida discreto $K_x$.
- Os prêmios são pagos no início de cada ano enquanto vivo e o benefício é pago no final do ano de morte.
- A perda é medida na emissão, então todos os fluxos de caixa são descontados ao tempo zero usando $v=1/(1+i)$.
- A fórmula da variância exige segundos momentos finitos e uma taxa de desconto bem definida $d=i/(1+i)$ com $i>-1$.

## Dedução

Condicione no tempo de vida discreto $K_x=k$. O benefício por morte tem valor presente $Bv^{k+1}$ e os prêmios pagos nos tempos $0,\dots,k$ têm valor presente $P\sum_{j=0}^k v^j=P(1-v^{k+1})/(1-v)=P(1-v^{k+1})/d$. Subtraindo, obtém-se $L_0(k)=Bv^{k+1}-P(1-v^{k+1})/d=(B+P/d)v^{k+1}-P/d$. Tomando esperanças sobre $K_x$, obtém-se $\mathrm{E}[L_0]=(B+P/d)A_x-P/d$. Usando $A_x=1-d\ddot a_x$, obtém-se $\mathrm{E}[L_0]=B A_x-P\ddot a_x$. Para a variância, o deslocamento constante $-P/d$ desaparece, logo $\operatorname{Var}(L_0)=(B+P/d)^2\operatorname{Var}(v^{K_x+1})$.

## Exemplo resolvido

Tome $B=100{,}000$, $P=2{,}500$, $i=0.05$ e uma morte no final do ano $n=10$. Então $v=20/21=0.952381$ e $v^{10}=0.613913$. A anuidade certa antecipada é $\ddot a_{\overline{10}|}=(1-0.613913)/(1/21)=8.107823$. A perda realizada é $100{,}000(0.613913)-2{,}500(8.107823)=61{,}391.33-20{,}269.56=41{,}121.77$. Se, em vez disso, a apólice tiver fatores de vida inteira $A_x=0.30$ e $\ddot a_x=12$ com prêmio $P=2{,}000$, a perda esperada é $100{,}000(0.30)-2{,}000(12)=6{,}000$. Para a variância com $P=2{,}500$ e variância unitária $4/81$, $B+P/d=152{,}500$ e $\operatorname{Var}(L_0)=152{,}500^2(4/81)=1.1485\times10^9$.

## Contraexemplo

A expressão $L_0=(B+P/d)Z-P/d$ pressupõe que os prêmios continuam até a morte, sem resgate ou limite de prazo. Para uma apólice temporária de $n$ anos, uma vida que sobrevive além de $n$ paga apenas $n$ prêmios e não recebe benefício, então usar o fator de vida inteira $P/d$ produz uma perda não nula para os sobreviventes em vez do valor correto $L_0=-P\ddot a_{\overline{n}|}$. Outra falha é tratar perda esperada zero como se a perda realizada fosse sempre zero; mesmo com o prêmio líquido, $L_0$ varia amplamente com o ano de morte e tem variância positiva sempre que a mortalidade é aleatória e os benefícios são descontados.

## Erro comum

Um erro comum é usar uma anuidade postecipada em vez de uma anuidade antecipada no valor presente dos prêmios. Como os prêmios são pagos no início do ano, o fator é $\ddot a_{\overline{k}|}=(1-v^k)/d$, não $a_{\overline{k}|}=(1-v^k)/i$. Outro erro é escalar a variância da perda apenas por $B^2$, esquecendo que o fluxo de prêmios também depende de $Z$ e acrescenta $P/d$ dentro do fator ao quadrado $(B+P/d)^2$. Por fim, misturar uma média arredondada no cálculo da variância pode produzir uma variância aparentemente negativa.

## Conceitos relacionados

Esta aula baseia-se em Princípio da equivalência e prêmios líquidos nivelados e Variância do valor presente do seguro e regra dos momentos. Ela fornece a base para Prêmios brutos, despesas e carregamento de lucro e Reservas prospectivas e provisões de prêmios líquidos.
