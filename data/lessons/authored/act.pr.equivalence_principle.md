# Princípio da equivalência e prêmios líquidos nivelados

O princípio da equivalência fixa o prêmio de modo que o valor presente esperado dos prêmios seja igual ao valor presente esperado dos benefícios na data de emissão. É a base atuarial padrão para prêmios líquidos e produz um prêmio que depende da mortalidade, dos juros e da cronologia dos benefícios, mas não das despesas da seguradora nem das metas de lucro. As fórmulas de prêmio líquido nivelado são o ponto de partida para prêmios comerciais e reservas matemáticas.

## Prêmio líquido anual nivelado para seguro de vida inteira

Para um seguro de vida inteira com capital segurado $B$, prêmio líquido anual $P$ pagável no início de cada ano de vigência enquanto o segurado sobreviver, e valor de seguro de vida inteira $A_x$ por unidade, a equivalência exige $P\ddot a_x=B A_x$. Assim, o prêmio líquido anual nivelado é $P=B A_x/\ddot a_x$. Aqui $\ddot a_x$ é a renda antecipada para o fluxo de pagamento de prêmios e $A_x$ é o valor do seguro para o benefício por morte; ambos devem usar as mesmas hipóteses de mortalidade e juros. Com $B=100.000$, $A_x=0,30$ e $\ddot a_x=12$, o prêmio é $P=100.000(0,30)/12=2.500$ por ano.

## Prêmio líquido para seguro temporário

Para o seguro temporário, o mesmo princípio fornece $P^1_{x:\overline{n}|}=B A^1_{x:\overline{n}|}/\ddot a_{x:\overline{n}|}$, em que tanto o numerador quanto o denominador estão restritos ao prazo de $n$ anos, pois a cobertura e os pagamentos de prêmios cessam no vencimento. Se $B=100.000$, $A^1_{x:\overline{n}|}=0,08$ e $\ddot a_{x:\overline{n}|}=8$, o prêmio anual temporário é $1.000$. Observe que o denominador é a renda antecipada temporária, não a renda antecipada de vida inteira; usar exposições de vida inteira subestimaria o prêmio, pois os prêmios cessam no ano $n$ e os benefícios também terminam ali.

## Prêmio líquido com período limitado de pagamento de prêmios

As apólices com prêmio limitado desacoplam o período de benefício do período de pagamento de prêmios. Se um benefício de vida inteira de $B$ é pago com prêmios ao longo de apenas $h$ anos, a equivalência é $P\ddot a_{x:\overline{h}|}=B A_x$, logo $P=B A_x/\ddot a_{x:\overline{h}|}$. Com $B=100.000$, $A_x=0,30$ e uma renda antecipada limitada de dez anos de 7,5, o prêmio anual limitado é $4.000$. O prêmio é maior que o prêmio nivelado de vida inteira porque o mesmo valor de benefício é distribuído por menos pagamentos esperados de prêmios. Se o período de pagamento de prêmios exceder o período de benefício, a fórmula deve ser ajustada, sob pena de a apólice acumular recursos em excesso.

## Definição e notação

O princípio da equivalência exige $\mathrm{E}[\text{VP dos prêmios na emissão}]=\mathrm{E}[\text{VP dos benefícios na emissão}]$ sob as hipóteses de mortalidade e juros da apólice. Para um prêmio líquido anual nivelado $P$ pagável enquanto vivo por $h$ anos sobre um benefício com valor presente atuarial $B A$, a equação é $P\ddot a_{x:\overline{h}|}=B A$, o que dá $P=B A/\ddot a_{x:\overline{h}|}$. Todos os fatores de renda e de seguro devem vir do mesmo modelo de sobrevivência e da mesma taxa de juros, e o período de pagamento de prêmios deve ter valor presente esperado positivo $\ddot a_{x:\overline{h}|}>0$.

## Hipóteses e escopo

- Mortalidade, juros e cronologia dos benefícios são fixos e conhecidos na emissão, sem carregamento de despesas nem margem de lucro no prêmio líquido.
- Os prêmios são nivelados e pagáveis no início de cada ano de vigência enquanto o segurado estiver vivo e dentro do período de pagamento de prêmios.
- Os benefícios são pagos conforme a cronologia de morte ou vencimento do contrato, e nenhuma taxa de apólice ou valor de resgate é incluída no cálculo líquido.
- O denominador da renda antecipada deve ser estritamente positivo; se a sobrevivência for nula ou o período de pagamento for vazio, a equivalência não pode determinar um prêmio finito.

## Dedução

Seja $L$ o valor presente dos benefícios futuros menos os prêmios líquidos futuros na emissão. A equivalência exige $\mathrm{E}[L]=0$. Para um benefício com valor presente esperado $B A$ e prêmios nivelados de $P$ pagáveis no início de cada ano enquanto vivo por $h$ anos, o valor presente esperado dos prêmios é $P\sum_{k=0}^{h-1}v^k{}_k p_x=P\ddot a_{x:\overline{h}|}$. Igualando $\mathrm{E}[L]=B A-P\ddot a_{x:\overline{h}|}=0$ e resolvendo, obtém-se $P=B A/\ddot a_{x:\overline{h}|}$. Para prêmios de vida inteira, faça $h=\infty$; para seguro temporário, substitua $A$ pelo valor do seguro temporário e $\ddot a$ pela renda antecipada temporária correspondente.

## Exemplo resolvido

Considere uma apólice de vida inteira sobre uma vida com idade $x$ com $B=100.000$, valor de seguro de vida inteira $A_x=0,30$ e renda antecipada de vida inteira $\ddot a_x=12$. O prêmio líquido anual nivelado é $P=100.000(0,30)/12=2.500$. Se a apólice, em vez disso, pagar benefícios apenas por dez anos com $A^1_{x:\overline{10}|}=0,08$ e $\ddot a_{x:\overline{10}|}=8$, então $P=100.000(0,08)/8=1.000$. Se o benefício de vida inteira for mantido, mas os prêmios forem limitados a dez anos com $\ddot a_{x:\overline{10}|}=7,5$, o prêmio sobe para $P=100.000(0,30)/7,5=4.000$. Em cada caso, multiplicar o prêmio pela renda antecipada correspondente retorna o valor do benefício: $2.500(12)=30.000$, $1.000(8)=8.000$ e $4.000(7,5)=30.000$.

## Contraexemplo

Usar a renda antecipada de vida inteira para precificar uma apólice temporária viola a equivalência ao longo do período efetivo da apólice. Se uma apólice temporária de dez anos com valor de benefício $8.000$ for precificada com uma renda antecipada de vida inteira de 12 em vez do valor de dez anos 8, o prêmio proposto é $8.000/12=666,67$, mas o valor presente de dez anos de prêmios é apenas $666,67(8)=5.333,33$, deixando um déficit de $2.666,67$. Outra falha é dividir por uma renda antecipada que inclui anos após o período de prêmios; isso subestima o prêmio e cria uma apólice que não consegue financiar seus benefícios em base esperada.

## Erro comum

Um erro comum é misturar uma fórmula de prêmio líquido com um denominador de prêmio comercial ou usar a renda postecipada em vez da renda antecipada. Como os prêmios são pagos no início do ano, o denominador deve ser $\ddot a$, não $a=\ddot a-1$. Dividir por $a$ em vez de $\ddot a$ superestima o prêmio porque remove o primeiro pagamento de prêmio do valor presente esperado. Outro erro é esquecer o capital segurado $B$ e reportar o prêmio por unidade de benefício quando um prêmio em moeda foi solicitado.

## Conceitos relacionados

Esta aula se baseia na identidade entre renda e seguro e em rendas contínuas. Ela fornece a base para a variável aleatória de perda futura na emissão.
