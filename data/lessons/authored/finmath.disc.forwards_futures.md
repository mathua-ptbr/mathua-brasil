# Preços de forwards, futuros e custo de carregamento

Um contrato a termo (forward) fixa hoje um preço para a entrega de um ativo em uma data futura. A precificação pelo custo de carregamento relaciona esse preço a termo ao preço à vista, à taxa de financiamento e a quaisquer custos de renda ou de armazenagem incorridos ao longo da vida do contrato. Os preços de futuros obedecem à mesma relação de não arbitragem quando se ignora o ajuste diário a mercado, e a pequena diferença entre futuros e forwards decorre de taxas de juros estocásticas e dos fluxos de caixa do ajuste diário a mercado.

## Forwards, futuros e custo de carregamento: definição e hipóteses

Seja $S_0>0$ o preço à vista, $r>-1$ a taxa livre de risco anual e $T\ge 0$ o tempo até a entrega. Para um ativo com dividend yield ou rendimento de conveniência contínuo $q\ge 0$ e sem custo de armazenagem, o preço a termo é
$$F_0=S_0 e^{(r-q)T}.$$
Com um valor presente discreto de armazenagem ou renda $C$ e capitalização discreta anual,
$$F_0=(S_0+C)(1+r)^T,$$
em que um custo de armazenagem eleva o preço a termo e uma renda em dinheiro o reduz. O valor justo de não arbitragem é o custo de comprar o ativo hoje e carregá-lo até a entrega, líquido do valor da renda recebida. A relação pressupõe mercados sem fricções, taxas e rendas conhecidas, ausência de inadimplência e ausência de restrições à venda a descoberto. Em $T=0$ o preço a termo é igual ao preço à vista; quando $q=0$ ele se simplifica para $S_0e^{rT}$; quando $q=r$ ele é igual ao preço à vista. Um preço de futuro difere de um preço a termo em geral porque os futuros se liquidam diariamente e reinvestem os ganhos a taxas variáveis, um ajuste de convexidade que se anula quando as taxas são determinísticas.

## Forwards, futuros e custo de carregamento: dedução e fórmulas centrais

Para deduzir a relação contínua, compre uma unidade do ativo hoje por $S_0$ e financie a compra à taxa $r$. Carregar o ativo até $T$ custa $S_0e^{rT}$, enquanto manter o ativo rende o dividendo ou rendimento de conveniência $q$, cujo valor reinvestido continuamente reduz o custo líquido de carregamento para $S_0e^{(r-q)T}$. O preço a termo deve ser igual a esse custo líquido de carregamento; caso contrário, um investidor pode obter lucro sem risco comprando à vista e vendendo o forward a descoberto quando $F_0$ está alto demais (cash-and-carry), ou vendendo à vista a descoberto e comprando o forward quando $F_0$ está baixo demais (reverse cash-and-carry). Na forma discreta, pague $S_0+C$ hoje e carregue o total até $T$ a $(1+r)^T$. O sinal do desalinhamento de preço é $F_{\text{observado}}-F_0$; um desalinhamento positivo convida ao cash-and-carry e um desalinhamento negativo convida ao reverse cash-and-carry.

## Forwards, futuros e custo de carregamento: exemplo resolvido e casos-limite

Suponha que uma ação seja negociada a 100 dólares, pague um dividend yield contínuo de 2 por cento e a taxa livre de risco com capitalização contínua seja de 5 por cento. Para um forward de um ano,
$$F_0=100e^{(0,05-0,02)\times 1}=100e^{0,03}=103,05\text{ dólares}.$$
Se o preço de futuro observado fosse 105,00 dólares, o desalinhamento com sinal seria $105,00-103,05=1,95$ dólares por unidade. Um investidor poderia comprar a ação a 100, vender o futuro a descoberto a 105,00 e carregar a posição por um ano para travar essa diferença, antes dos custos de transação e dos efeitos de margem. No caso-limite $q=0,05$ igual à taxa, o expoente se anula e o preço a termo é igual a 100 dólares; em $T=0$ todo preço a termo colapsa para o preço à vista, independentemente de $q$.

## Contraexemplo e armadilhas comuns

A afirmação de que os dividendos sempre elevam o preço a termo é falsa. Se $q>r$ e $T>0$, o dividend yield reduz o custo líquido de carregamento e faz o preço a termo ficar abaixo do preço à vista. Por exemplo, com $S_0=100$, $r=3$ por cento, $q=5$ por cento e $T=1$, o preço a termo é $100e^{-0,02}\approx 98,02$ dólares, que está abaixo do preço à vista. A fórmula satisfaz preço à vista positivo e rendimentos não negativos e mostra por que custos de armazenagem e renda entram com sinais opostos.

### Erro comum

Um erro comum é igualar o preço a termo a $S_0(1+r)^T$ ignorando dividendos ou custos de armazenagem, ou subtrair um dividendo futuro do preço à vista sem descontá-lo para o tempo zero. Outro erro é tratar um preço de futuro como exatamente um preço a termo quando as taxas de juros são estocásticas, o que ignora o ajuste de convexidade da liquidação diária, ou esquecer que uma arbitragem de cash-and-carry também exige financiar a compra à vista e lidar com chamadas de margem.

## Conceitos relacionados

Esta aula se apoia em capitalização contínua e discreta e em valor presente. Ela conduz aos payoffs de opções e à paridade put-call, à precificação de opções com dividendos discretos e contínuos e às relações de carry de commodities e de câmbio usadas na gestão de risco.
