# Prêmios brutos, despesas e carregamento de lucro

Os prêmios brutos incluem o custo líquido dos benefícios mais margens para despesas, comissões, impostos e lucro. A equação do prêmio bruto equilibra o valor presente de todos os prêmios com o valor presente dos benefícios e despesas, frequentemente com as despesas divididas em valores por apólice e percentuais do prêmio. Resolver a equação de equilíbrio para o prêmio fornece o prêmio efetivamente cobrado dos segurados.

## Prêmio bruto com comissão percentual e despesas fixas

Suponha uma apólice com capital segurado $B$ e valor do seguro $A$ tenha anuidade antecipada anual $\ddot a$, despesa inicial $E_0$ na emissão, despesa anual fixa $e$ e comissão $c$ como fração de cada prêmio. Igualando os valores presentes, obtém-se $G\ddot a=B A+E_0+(e+cG)\ddot a$, que se rearranja para $G=(B A+E_0+e\ddot a)/((1-c)\ddot a)$. O fator $(1-c)$ no denominador reflete que cada unidade monetária do prêmio financia simultaneamente benefícios e custos, enquanto apenas $1-c$ fica disponível líquido de comissão. Com $B=100{,}000$, $A=0.30$, $\ddot a=12$, $E_0=2{,}000$, $e=200$ e $c=0.10$, o prêmio bruto é $(30{,}000+2{,}000+2{,}400)/((0.90)(12))=34{,}400/10.8=3{,}185.19$.

## Prêmio bruto com margem de lucro alvo

Quando despesas e lucro são especificados como percentuais do prêmio sem valores fixos, a equação do prêmio bruto é $G\ddot a=B A+(c+r)G\ddot a$, em que $c$ é a razão de despesas e $r$ a margem de lucro alvo. Resolvendo, obtém-se $G=B A/((1-c-r)\ddot a)$. Para $B=100{,}000$, $A=0.30$, $\ddot a=12$, $c=0.10$ e $r=0.05$, o prêmio bruto é $30{,}000/((0.85)(12))=30{,}000/10.2=2{,}941.18$. O carregamento combinado $c+r=0.15$ significa que 15 por cento de cada prêmio é desviado do financiamento dos benefícios, de modo que o denominador encolhe por um fator de 0.85 e o prêmio sobe em relação ao prêmio líquido de $2{,}500$.

## Prêmio bruto para seguro temporário com despesa de aquisição

Para seguro temporário com período de prêmio curto, o mesmo equilíbrio inclui despesas de aquisição distribuídas sobre a anuidade antecipada temporária. Se $B=100{,}000$, valor do seguro temporário $A^1_{x:\overline{n}|}=0.08$, anuidade antecipada temporária $\ddot a_{x:\overline{n}|}=8$, despesa inicial $E_0=1{,}500$ e despesa anual fixa $e=150$, então $G=(B A^1_{x:\overline{n}|}+E_0+e\ddot a_{x:\overline{n}|})/\ddot a_{x:\overline{n}|}$. Substituindo, obtém-se $G=(8{,}000+1{,}500+1{,}200)/8=10{,}700/8=1{,}337.50$. A despesa inicial sozinha acrescenta $E_0/\ddot a=187.50$ por ano além do prêmio líquido e da despesa recorrente.

## Definição e notação

A equação de equilíbrio do prêmio bruto é $\mathrm{E}[\text{PV gross premiums}]=\mathrm{E}[\text{PV benefits}]+\mathrm{E}[\text{PV expenses and margins}]$. Para um prêmio bruto nivelado $G$, valor presente dos benefícios $B A$, anuidade antecipada $\ddot a$, despesa inicial $E_0$, despesa anual fixa $e$ e termos de carregamento proporcionais $c$ (comissão) e $r$ (margem de lucro), a equação geral é $G\ddot a=B A+E_0+(e+(c+r)G)\ddot a$. A resolução exige $1-c-r>0$ e $\ddot a>0$; caso contrário, não existe prêmio positivo finito.

## Hipóteses e escopo

- Todos os prêmios, despesas e benefícios são avaliados na mesma data de emissão usando hipóteses consistentes de sobrevivência e juros, a menos que o momento das despesas difira explicitamente.
- Os percentuais de despesas aplicam-se a cada prêmio bruto e as despesas fixas são incorridas enquanto a apólice permanece em vigor conforme o padrão declarado.
- As despesas iniciais ocorrem na emissão e não persistem; despesas de renovação e comissões podem depender do prêmio ou da duração conforme especificado.
- Uma solução positiva finita exige o carregamento proporcional total $c+r<1$ e uma anuidade antecipada estritamente positiva.

## Dedução

Comece com a identidade de valor presente para uma apólice: prêmios esperados mais qualquer contribuição inicial igualam benefícios esperados mais despesas e lucro. Para prêmios anuais nivelados $G$ pagáveis enquanto vivo ao longo do período de prêmio, o valor esperado do prêmio é $G\ddot a$. Os benefícios contribuem com $B A$, as despesas iniciais com $E_0$, as despesas anuais fixas com $e\ddot a$, a comissão com $cG\ddot a$ e a margem de lucro com $rG\ddot a$. Combinando, obtém-se $G\ddot a=B A+E_0+e\ddot a+(c+r)G\ddot a$. Mova os termos com $G$ para a esquerda e fatore: $G(1-c-r)\ddot a=B A+E_0+e\ddot a$. Dividindo por $(1-c-r)\ddot a$, obtém-se a fórmula do prêmio bruto. Cada simplificação nas seções é essa equação com os termos não utilizados igualados a zero.

## Exemplo resolvido

Considere uma apólice de vida inteira com $B=100{,}000$, $A=0.30$ e $\ddot a=12$. Primeiro tome $E_0=2{,}000$, $e=200$, $c=0.10$ e sem margem de lucro. Então $G\ddot a=30{,}000+2{,}000+200(12)+0.10G(12)$, logo $0.90(12)G=34{,}400$ e $G=3{,}185.19$. Se, em vez disso, despesas e lucro forem puramente proporcionais com $c=0.10$ e $r=0.05$ e sem valores fixos, $G=30{,}000/((0.85)(12))=2{,}941.18$. Por fim, para uma apólice temporária com $B A^1=8{,}000$, $\ddot a=8$, $E_0=1{,}500$ e $e=150$, o prêmio bruto é $(8{,}000+1{,}500+1{,}200)/8=1{,}337.50$. Em cada caso, multiplicar o prêmio pela anuidade antecipada retorna o valor dos benefícios mais as despesas.

## Contraexemplo

Se $c+r\ge1$, a fórmula do prêmio bruto tem denominador zero ou negativo e nenhum prêmio positivo finito pode financiar o contrato. Por exemplo, com $c=0.70$ e $r=0.30$, cada unidade monetária do prêmio é inteiramente consumida pela comissão e pela meta de lucro, nada restando para os benefícios. Uma segunda falha é ignorar as despesas no prêmio, mas depois subtraí-las do excedente; isso cria uma perda esperada imediata mesmo que o prêmio líquido satisfizesse a equivalência. Por fim, tratar as despesas iniciais como percentual do prêmio é errado quando elas são fixas por apólice, pois dividir por $(1-c-r)$ não recuperaria um custo de aquisição fixo em unidades monetárias.

## Erro comum

Um erro comum é colocar a adição da comissão no numerador como $(1+c)$ em vez de subtrair $c$ do denominador. Como a comissão é uma fração do próprio prêmio, $cG\ddot a$ deve ir para o lado esquerdo, resultando em $(1-c)$ no denominador; usar $(1+c)$ subestima o prêmio bruto. Outro erro frequente é aplicar a margem de lucro aos benefícios em vez de ao prêmio, ou misturar o prêmio líquido com uma razão de despesas bruta; o percentual de carregamento deve multiplicar o mesmo prêmio bruto que está sendo calculado.

## Conceitos relacionados

Esta lição baseia-se em Variável aleatória de perda futura na emissão. Ela fornece a base para Teste de lucro por fluxo de caixa e cotas patrimoniais.
