# Dividendos discretos e fronteiras de exercício antecipado

Um dividendo em dinheiro conhecido pago antes do vencimento de uma opção altera tanto as relações de paridade quanto as decisões de exercício antecipado. O preço da ação cai aproximadamente o valor do dividendo na data ex-dividendo, e o titular de uma opção de compra (call) não recebe o dividendo, a menos que a call seja exercida antes dessa data. Isso cria um incentivo ao exercício antecipado para calls americanas que está ausente quando o ativo subjacente não paga dividendos.

## Dividendos discretos e exercício antecipado: definição e hipóteses

Suponha que uma ação pague um dividendo em dinheiro discreto e conhecido $D>0$ na data ex-dividendo $t_d$ antes do vencimento da opção $T$, com taxa de desconto anual $r>-1$. O valor presente do dividendo é $PV(D)=D/(1+r)^{t_d}$. Para um contrato a termo com vencimento em $T$,
$$F_0=\left(S_0-PV(D)\right)(1+r)^T,$$
e para um termo de um ano com um dividendo pago no vencimento isso se simplifica para $F_0=S_0(1+r)-D$. A paridade put-call europeia com dividendos torna-se
$$p+S_0=c+\frac{K}{(1+r)^T}+PV(D),$$
que se resolve para $c=p+S_0-K/(1+r)^T-PV(D)$. Uma call americana pode ser exercida de forma ótima imediatamente antes da data ex-dividendo se o dividendo exceder o valor temporal perdido ao exercer antecipadamente; para uma call com preço bem acima do exercício (deep in-the-money) e pouco valor temporal restante, capturar $D$ pode superar a vantagem de esperar. As relações pressupõem que o valor e a data do dividendo são conhecidos com certeza, sem impostos ou custos de transação, taxa constante e sem outras ações corporativas. Quando $D=0$, os termos do dividendo desaparecem e recuperam-se as fórmulas padrão de paridade e de termo sem dividendos.

## Dividendos discretos e exercício antecipado: dedução e fórmulas centrais

Uma ação comprada hoje dá direito ao dividendo se mantida até a data ex, enquanto uma call dá ao titular o direito de comprar a ação mais tarde e, portanto, não dá direito ao dividendo, a menos que o exercício ocorra antes da data ex. Para deduzir a paridade, compare a carteira A (uma call mais um título que paga $K$ em $T$) com a carteira B (uma put mais uma ação). A carteira B recebe o dividendo $D$ em $t_d$; se esse dividendo for reinvestido à taxa $r$ até $T$, seu valor terminal é $D(1+r)^{T-t_d}$, enquanto a carteira A não recebe dividendo. Adicionar a carteira A um fundo separado que detém o valor presente do dividendo faz os pagamentos terminais coincidirem, resultando na equação de paridade ajustada pelo dividendo. Para o preço a termo, subtraia $PV(D)$ do custo à vista porque o titular do ativo subjacente recebe o dividendo enquanto o comprador do termo não o recebe; o custo líquido de carregamento é $(S_0-PV(D))(1+r)^T$. O exercício antecipado de uma call americana imediatamente antes da data ex compara o dividendo $D$ recebido ao exercer com o valor temporal e os juros sobre o preço de exercício que seriam mantidos ao esperar.

## Dividendos discretos e exercício antecipado: exemplo resolvido e casos-limite

Considere uma ação negociada a 100 dólares, um dividendo de 5 dólares pago no vencimento da opção em um ano, um preço de exercício de 100 dólares, uma taxa livre de risco de 5 por cento com capitalização anual e um preço de put europeia de 6 dólares. O valor presente do dividendo é $5/1.05=4.7619$ dólares, e a paridade fornece
$$c=p+S_0-\frac{K+D}{1.05}=6+100-\frac{105}{1.05}=6.00\text{ dólares}.$$
O preço a termo de um ano com o dividendo pago no vencimento é $F_0=100(1.05)-5=100.00$ dólares. Se nenhum dividendo fosse pago, o preço a termo seria 105 dólares. No caso-limite em que o dividendo é zero, a equação de paridade se reduz a $c=p+S_0-K/(1+r)^T$ e o preço a termo é $S_0(1+r)$; quando o dividendo é pago imediatamente no instante zero, $PV(D)=D$ e o preço da ação ex-dividendo cai para $S_0-D$.

## Contraexemplo e armadilhas comuns

A regra sem dividendos de que uma call americana nunca é exercida antecipadamente de forma ótima é falsa quando há um dividendo. Suponha que uma call americana com preço bem acima do exercício tenha preço de exercício de 50 dólares, a ação seja negociada a 100 dólares e um dividendo de 10 dólares fique ex-dividendo amanhã. A call tem pouco valor temporal restante porque já está bem acima do exercício, enquanto esperar até depois da data ex perde o dividendo de 10 dólares porque o preço da ação cairá aproximadamente 10 dólares. Exercer imediatamente antes da data ex captura o dividendo e preserva o pagamento intrínseco $100-50=50$ dólares. O exemplo satisfaz preço de exercício, preço da ação e dividendo positivos e mostra por que o teorema sem dividendos exige a hipótese de dividendo zero.

### Erro comum

Um erro comum é subtrair o dividendo integral do preço à vista sem descontá-lo para o instante zero quando ele é pago mais tarde, ou usar as fórmulas de paridade e de termo sem o termo do dividendo. Outro erro é tratar a queda do preço ex-dividendo como exatamente igual ao dividendo, independentemente de impostos, microestrutura de mercado ou momento, ou supor que o exercício antecipado de uma call americana nunca é ótimo quando existem dividendos. Para um dividendo discreto, coloque sempre seu valor presente na data correta $t_d$ e compare o ganho do dividendo com o valor temporal da opção na data ex.

## Conceitos relacionados

Esta aula baseia-se em parada ótima de opções americanas, paridade put-call e precificação a termo pelo custo de carregamento. Ela conduz aos dividendos contínuos na fórmula de Merton, às fronteiras de exercício antecipado de calls americanas em torno das datas ex-dividendo e à precificação de opções de ações de funcionários e opções de índices com calendários de dividendos conhecidos.
