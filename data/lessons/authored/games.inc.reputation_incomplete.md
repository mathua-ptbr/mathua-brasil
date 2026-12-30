# Construção de reputação sob informação incompleta

Modelos de reputação explicam por que uma empresa ou jogador pode sacrificar o pagamento de curto prazo para preservar uma imagem de firmeza ou competência quando os oponentes têm incerteza sobre seu tipo. A informação incompleta cria uma pequena probabilidade de um tipo comprometido, e os tipos normais podem imitar esse tipo para influenciar crenças futuras. A reputação pode dissuadir a entrada, sustentar a cooperação ou garantir melhores termos contratuais até que o desenrolar em horizonte finito limite seu valor.

## Sobrevivência da reputação ao longo dos períodos

Se uma reputação é preservada de forma independente a cada período com probabilidade de $q$ por cento e há inicialmente $C$ cadeias, o número esperado que ainda preserva a reputação após $n$ períodos é
$$C\left(\frac{q}{100}\right)^n.$$
Por exemplo, com $C=4000$, $q=80$ e $n=2$, o número esperado é $4000(0,8)^2=2560$. Quando $q$ é fixo e os períodos são independentes, a sobrevivência decai geometricamente e o efeito marginal de mais um período diminui proporcionalmente.

## Ganhos de imitação nos primeiros períodos

Um tipo normal pode imitar um tipo firme por vários períodos iniciais para obter um pagamento de dissuasão em vez do pagamento por ser percebido como brando. Se a imitação rende $d$ por período em vez de $e$ por $k$ períodos, o ganho total é
$$k(d-e).$$
Por exemplo, com $k=4$, $d=35$ e $e=20$, o ganho total é $4(15)=60$. O tipo normal troca esse ganho pelo risco de revelar seu tipo ou por obrigações futuras que a imitação pode criar.

## Valor esperado do investimento em reputação

Se investir em reputação custa $C$ e gera um benefício de dissuasão $B$ com probabilidade de $q$ por cento, o valor líquido esperado é
$$E[\text{líquido}]=\frac{q}{100}B-C.$$
Por exemplo, com $q=40$, $B=500$ e $C=150$, o valor líquido esperado é $0,4(500)-150=50$, então o investimento compensa. Se o custo sobe para 250, o valor líquido passa a ser $-50$ e a empresa não deve investir. A reputação é valiosa quando o benefício ponderado pela probabilidade supera o custo.

## Definição

Um jogo de reputação com informação incompleta tem um jogador de vida longa que pode ser um tipo comprometido, que sempre joga uma ação firme, ou um tipo normal, que maximiza o pagamento descontado, com uma pequena probabilidade a priori do tipo comprometido. Oponentes de vida curta observam ações passadas e formam crenças sobre o tipo. Uma estratégia de reputação para o tipo normal especifica ações em cada história, e as crenças são atualizadas pela regra de Bayes. Em jogos de loja em cadeia com horizonte finito, a indução retroativa implica que o tipo normal acaba imitando o tipo firme até o último período.

## Dedução

Suponha que um incumbente do tipo normal enfrente um entrante de vida curta a cada período. Se o incumbente acomoda, revela-se como normal e obtém o pagamento de acomodação $e$ em todos os períodos restantes. Se luta nos primeiros períodos, os entrantes atualizam suas crenças na direção do tipo firme e ficam de fora, dando ao incumbente o pagamento de dissuasão $d>e$. Ao longo de $k$ períodos iniciais, o ganho acumulado de imitação é $k(d-e)$ antes que o desenrolar do período final force a acomodação. Para o investimento em reputação com sucesso probabilístico $q/100$, o valor líquido esperado é linear em $q$ e o limiar de investimento é $B q/100\ge C$.

## Exemplo resolvido

Uma loja em cadeia opera por $T=3$ períodos contra entrantes sucessivos. Um incumbente normal ganha 30 por período quando os entrantes ficam de fora e 12 por período quando eles entram. Ao imitar um tipo firme nos 2 primeiros períodos, mantém os entrantes de fora e ganha $2(30-12)=36$ em relação a acomodar imediatamente. Se construir essa reputação exige um custo de compromisso $C=25$, o ganho líquido é $36-25=11$, então vale a pena construir a reputação. Em um horizonte mais longo, o ganho escala com o número de períodos iniciais, enquanto o período final ainda se desenrola.

## Contraexemplo

A reputação não tem valor no período final se os oponentes sabem que o jogo termina e o tipo comprometido tem medida zero nesse momento. A indução retroativa no último período faz o tipo normal acomodar, o que destrói o valor de sinal da firmeza no penúltimo período, e em um jogo puramente finito sem tipos comprometidos persistentes o desenrolar pode eliminar a reputação completamente. A reputação também falha em dissuadir se os entrantes são suficientemente pacientes e podem testar a empresa repetidamente.

### Erro comum

Os estudantes às vezes contam o benefício de dissuasão em todos os períodos, inclusive aqueles após o tipo ser revelado, ou ignoram o custo da imitação. Separe os períodos em que a reputação altera crenças dos períodos após a revelação, e compare o benefício esperado com o custo explícito do investimento.

## Conceitos relacionados

Esta aula se baseia em Equilíbrio bayesiano perfeito e atualização de crenças e Jogos repetidos finitamente e desenrolar.
