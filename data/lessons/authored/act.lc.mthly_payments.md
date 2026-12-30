# Anuidades pagáveis mensalmente e m-ésimos e Woolhouse

Contratos reais de anuidades e seguros frequentemente pagam mensalmente, trimestralmente ou semestralmente, em vez de anualmente. A frequência fracionária de pagamentos altera tanto a cronologia dos fluxos de caixa quanto os fatores de desconto aplicáveis, introduzindo taxas nominais de juros e de desconto m-ésimas. As relações exatas usam essas taxas nominais, enquanto as aproximações de Woolhouse expressam anuidades m-ésimas em termos de valores anuais e da força de mortalidade.

## Fator de desconto m-ésimo d^(m)

Para m pagamentos por ano, a taxa nominal de juros m-ésima $i^{(m)}$ e a taxa de desconto $d^{(m)}$ satisfazem $1+i=(1+i^{(m)}/m)^m$ e $1-d=(1-d^{(m)}/m)^m$, equivalentemente $i^{(m)}=m((1+i)^{1/m}-1)$ e $d^{(m)}=m(1-(1+i)^{-1/m})$. O fator de desconto efetivo de um período para um período de um m-ésimo é $(1+i)^{-1/m}$. Para $i=0,06$ e $m=12$, $i^{(12)}=12(1,06^{1/12}-1)=0,058411$ e $d^{(12)}=12(1-1,06^{-1/12})=0,058128$. Observe que $d^{(m)}<d<i$ e $i^{(m)}<i$ à medida que a frequência de capitalização aumenta.

## Anuidade de vida inteira m-ésima sob UDD

Sob a hipótese de distribuição uniforme de mortes, um seguro de vida inteira m-ésimo que paga uma unidade ao final do período m-ésimo de morte é $A_x^{(m)}=(i/i^{(m)})A_x$. A anuidade de vida inteira m-ésima antecipada correspondente satisfaz a identidade fracionária $1-d^{(m)}\ddot a_x^{(m)}=A_x^{(m)}$, de modo que $\ddot a_x^{(m)}=(1-A_x^{(m)})/d^{(m)}$. Para $A_x=0,40$, $i=0,06$ e $m=12$, $A_x^{(12)}=(0,06/0,058411)(0,40)=0,410884$ e $\ddot a_x^{(12)}=(1-0,410884)/0,058128=10,134859$. Pagamentos mais frequentes que anuais são menos descontados, de modo que o valor da anuidade m-ésima é maior que o de uma anuidade anual com taxas equivalentes, enquanto o seguro m-ésimo também é ligeiramente maior sob UDD.

## Aproximação de Woolhouse para anuidade m-ésima

A aproximação de Woolhouse expressa uma anuidade antecipada m-ésima diretamente em termos da anuidade antecipada anual, da força de mortalidade e da força de juros: $\ddot a_x^{(m)}\approx\ddot a_x-\frac{m-1}{2m}-\frac{m^2-1}{12m^2}(\mu_x+\delta)$. A primeira correção leva em conta a mudança dos pagamentos da periodicidade anual para a m-ésima, e a segunda corrige a curvatura da função de sobrevivência-desconto por meio de $\mu_x+\delta$. Com $\ddot a_x=12$, $\mu_x=0,02$, $i=0,06$ (de modo que $\delta=0,058269$) e $m=12$, a correção é $11/24=0,458333$ mais $(143/1728)(0,078269)=0,006477$, resultando em $\ddot a_x^{(12)}\approx11,535190$. A aproximação funciona melhor quando a mortalidade e os juros são moderados e m não é muito grande.

## Definição e notação

Para inteiro $m\ge1$ e taxa de juros efetiva anual $i>-1$, defina $i^{(m)}=m((1+i)^{1/m}-1)$ e $d^{(m)}=m(1-(1+i)^{-1/m})$. A anuidade de vida inteira antecipada m-ésima sob UDD é $\ddot a_x^{(m)}$, pagando $1/m$ em cada período m-ésimo ou, equivalentemente, uma unidade por ano no total, nos inícios m-ésimos; sua identidade é $1-d^{(m)}\ddot a_x^{(m)}=A_x^{(m)}$ com $A_x^{(m)}=(i/i^{(m)})A_x$. A aproximação de Woolhouse para uma anuidade antecipada de uma unidade por ano é $\ddot a_x^{(m)}\approx\ddot a_x-(m-1)/(2m)-((m^2-1)/(12m^2))(\mu_x+\delta)$ com $\delta=\ln(1+i)$.

## Hipóteses e escopo

- Os pagamentos são constantes dentro de cada ano e ocorrem no início de cada período m-ésimo para valores de anuidade antecipada.
- A relação UDD $A_x^{(m)}=(i/i^{(m)})A_x$ exige que as mortes sejam uniformemente distribuídas dentro de cada ano de idade.
- Os juros são constantes e convertem-se à taxa nominal m-ésima declarada; $m$ é um inteiro positivo.
- A expansão de Woolhouse é uma aproximação que descarta derivadas de ordem superior da função de sobrevivência-desconto e é mais precisa para mortalidade e juros moderados.

## Dedução

Partindo de um ano de acumulação, $(1+i^{(m)}/m)^m=1+i$, extraindo raízes m-ésimas obtém-se $1+i^{(m)}/m=(1+i)^{1/m}$ e $i^{(m)}=m((1+i)^{1/m}-1)$. De modo análogo, $1-d^{(m)}/m=(1+i)^{-1/m}$ fornece $d^{(m)}=m(1-(1+i)^{-1/m})$. Sob UDD, integrar o benefício por morte ao final do período m-ésimo de morte produz o fator padrão $A_x^{(m)}=(i/i^{(m)})A_x$. A identidade fracionária anuidade-seguro decorre de dividir um real entre o benefício por morte ao final do período m-ésimo e a taxa de desconto m-ésima vezes a anuidade antecipada: $1=A_x^{(m)}+d^{(m)}\ddot a_x^{(m)}$. A fórmula de Woolhouse vem de uma expansão de Euler-Maclaurin da soma m-ésima das probabilidades de sobrevivência descontadas em torno da integral anual.

## Exemplo resolvido

Tome $i=0,06$, $m=12$ e mortalidade UDD com $A_x=0,40$. Primeiro, $i^{(12)}=12(1,06^{1/12}-1)=0,058411$, de modo que $A_x^{(12)}=(0,06/0,058411)(0,40)=0,410884$. Em seguida, $d^{(12)}=12(1-1,06^{-1/12})=0,058128$, de modo que $\ddot a_x^{(12)}=(1-0,410884)/0,058128=10,134859$. Como verificação, $1-0,058128(10,134859)=1-0,589116=0,410884$, retornando o valor do seguro m-ésimo. Para a aproximação de Woolhouse com $\ddot a_x=12$ e $\mu_x=0,02$, $\delta=\ln(1,06)=0,058269$, as correções são 0,458333 e 0,006477, resultando em 11,535190.

## Contraexemplo

A relação UDD $A_x^{(m)}=(i/i^{(m)})A_x$ falha se as mortes se concentram em momentos específicos dentro do ano, como no início do mês seguinte ao diagnóstico. Nesse caso, a cronologia dos pagamentos m-ésimos não é uniformemente distribuída e o fator $i/i^{(m)}$ distorce o desconto. A fórmula de Woolhouse também se degrada se a força de mortalidade variar bruscamente dentro do ano ou se $\mu_x+\delta$ for grande. Por exemplo, usar a fórmula de Woolhouse de primeira ordem com apenas $(m-1)/(2m)$ em juros altos e idade avançada omite o termo de curvatura; com $\mu_x=0,20$, $\delta=0,10$ e $m=12$, o termo omitido é $(143/1728)(0,30)=0,0248$ anos de valor de anuidade, um erro perceptível.

## Erro comum

Um erro comum é converter uma taxa de juros anual em uma taxa m-ésima dividindo por $m$, escrevendo $i^{(12)}=0,06/12=0,005$ por mês, sem capitalização. A taxa nominal anual é $12[(1,06)^{1/12}-1]=0,058411$, e tratar $0,06/12$ como a taxa periódica superestima o rendimento efetivo anual. Outro erro é aplicar a identidade anual $A_x=1-d\ddot a_x$ a pagamentos m-ésimos; a identidade fracionária correta usa $d^{(m)}$ e $A_x^{(m)}$, não $d$ e $A_x$. Por fim, Woolhouse é uma aproximação, então seu resultado deve ser rotulado como aproximado, e não tratado como uma relação exata.

## Conceitos relacionados

Esta aula baseia-se em Identidade anuidade-seguro, anuidades contínuas e hipótese de distribuição uniforme de mortes em idades fracionárias. Ela dá suporte a aplicações posteriores de agregação de risco e capital no domínio.
