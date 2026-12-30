# Teoria de precificação por arbitragem e modelos lineares de fatores

A teoria de precificação por arbitragem precifica ativos por meio de exposições lineares a fatores, em vez de um único portfólio de mercado. Se muitos ativos são movidos por um pequeno número de fatores comuns, então carteiras bem diversificadas com as mesmas sensibilidades aos fatores devem obter o mesmo retorno esperado; caso contrário, é possível construir uma carteira de arbitragem de custo zero.

## Teoria de precificação por arbitragem e modelos de fatores: definição e hipóteses

Um modelo linear de retorno com $K$ fatores escreve os retornos dos ativos como
$$R_i=a_i+\sum_{k=1}^{K}\beta_{ik}F_k+\varepsilon_i,$$
em que $F_k$ são as realizações dos fatores comuns, $\beta_{ik}$ são as cargas fatoriais e $\varepsilon_i$ é um choque idiossincrático com $E[\varepsilon_i]=0$ e exposição desprezível em uma carteira bem diversificada. A teoria de precificação por arbitragem implica que os retornos esperados de carteiras bem diversificadas satisfazem
$$E[R_i]=r_f+\sum_{k=1}^{K}\beta_{ik}\lambda_k,$$
em que $\lambda_k$ é o prêmio de risco por unidade do fator $k$. Para uma carteira com pesos $w_i$, os betas dos fatores são lineares, $\beta_{p,k}=\sum_i w_i\beta_{ik}$, e o retorno esperado é a mesma combinação ponderada. Uma carteira neutra em fatores tem $\sum_i w_i\beta_{ik}=0$ para todo fator. A dedução pressupõe ausência de arbitragem, uma estrutura linear de fatores, um número pequeno de fatores em relação ao número de ativos e carteiras bem diversificadas; não exige o único fator de mercado do CAPM e não determina o intercepto idiossincrático $a_i$ de um título individual.

## Teoria de precificação por arbitragem e modelos de fatores: dedução e fórmulas centrais

Construa $K$ carteiras que mimetizam fatores, cada uma com exposição um a um fator e zero aos demais. Qualquer carteira bem diversificada pode ser escrita como uma combinação do ativo livre de risco e dessas $K$ carteiras de fatores usando seu vetor de betas. Suponha que duas dessas combinações tivessem retornos esperados diferentes, mas exposições idênticas aos fatores. Venda a descoberto a carteira cara e compre a barata: a posição tem custo líquido zero, exposição fatorial zero e risco idiossincrático diversificado para quase zero entre muitos ativos, deixando um pagamento esperado positivo com risco que tende a zero, o que é uma arbitragem. A ausência de arbitragem, portanto, força o retorno esperado a ser linear no vetor de betas, o que dá a equação de precificação da APT. Para uma posição neutra em fatores com dois ativos, resolver $w_A\beta_A+(1-w_A)\beta_B=0$ dá $w_A=-\beta_B/(\beta_A-\beta_B)$.

## Teoria de precificação por arbitragem e modelos de fatores: exemplo resolvido e casos-limite

Suponha que a taxa livre de risco seja 2 por cento e que dois prêmios de risco de fatores sejam 4 por cento e 3 por cento. Um ativo com exposições $\beta_1=1,2$ e $\beta_2=0,5$ tem retorno esperado pela APT
$$E[R]=2+1,2(4)+0,5(3)=8,30\text{ por cento}.$$
Para uma carteira neutra em fatores usando dois ativos com betas 1,5 e 0,5,
$$w_A(1,5)+(1-w_A)(0,5)=0,$$
logo $w_A=-0,5/1,0=-0,50$. O investidor vende a descoberto 50 por cento da carteira no ativo A e mantém 150 por cento no ativo B, obtendo exposição fatorial líquida zero. Como verificações de fronteira, um ativo com beta zero em todos os fatores rende a taxa livre de risco, e uma APT de fator único com o mercado como único fator se reduz à equação de retorno esperado do CAPM.

## Contraexemplo e armadilhas comuns

A afirmação de que a APT determina um retorno esperado para cada ativo individual é falsa. A APT restringe carteiras bem diversificadas cujo risco idiossincrático foi diversificado; um ativo individual pode ter uma componente esperada idiossincrática $a_i$ não nula, não vinculada aos seus betas de fatores. Por exemplo, uma ação com beta zero em todos os fatores pode ter retorno esperado acima da taxa livre de risco se suas notícias idiossincráticas tiverem média positiva, sem criar arbitragem, porque um único ativo ainda carrega risco idiossincrático não diversificável. O exemplo respeita um modelo linear de fatores e mostra por que a APT é mais fraca do que uma fórmula completa de precificação de ativos para títulos arbitrários.

### Erro comum

Um equívoco comum é que um modelo de fatores deve ter exatamente um fator ou que os betas da APT são iguais ao beta de mercado do CAPM. Modelos multifatoriais incluem termos como fatores de tamanho, valor, momento ou crédito, e a equação da APT exige um prêmio de risco por fator. Outro erro é supor que uma carteira neutra em fatores tem retorno esperado zero; a neutralidade remove a exposição aos fatores, mas a taxa livre de risco e quaisquer componentes de precificação incorreta permanecem, e os pesos devem somar um para uma carteira totalmente investida.

## Conceitos relacionados

Esta aula se apoia no modelo de precificação de ativos de capital, na covariância e no posto em álgebra linear. Ela fundamenta modelos multifatoriais empíricos, carteiras que mimetizam fatores, atribuição de desempenho e hedge neutro em fatores, e se conecta à decomposição da variância da carteira na análise de paridade de risco.
