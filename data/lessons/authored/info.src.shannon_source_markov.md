# Codificação de fonte em blocos para fontes de Markov

Para uma fonte de Markov estacionária e ergódica, a taxa de entropia substitui a entropia de um único símbolo como limite assintótico de compressão. A entropia de bloco é exatamente aditiva para cadeias de primeira ordem depois de contabilizar a marginal estacionária e a entropia condicional.

## Entropia de bloco e taxa de fontes de Markov

Seja $\{X_n\}$ uma cadeia de Markov estacionária de primeira ordem com matriz de transição $P$ e distribuição estacionária $\pi$. Sua taxa de entropia é a entropia condicional do próximo símbolo dado o estado atual:
$$H(\mathcal X)=H(X_2\mid X_1)=\sum_{i,j}\pi_i P_{ij}\log_2\frac1{P_{ij}}=\sum_i \pi_i H(P_{i\cdot}).$$
Pela regra da cadeia e pela estacionariedade, a entropia de bloco é igual a
$$H(X_1,\dots,X_n)=H(X_1)+(n-1)H(\mathcal X).$$
A entropia do primeiro símbolo é $H(\pi)$, enquanto cada termo condicional subsequente é igual à taxa.

## Blocos típicos e atingibilidade

O teorema de Shannon-McMillan-Breiman para fontes de Markov estacionárias e ergódicas afirma que $-\frac1n\log_2 p(X_1,\dots,X_n)\to H(\mathcal X)$ em probabilidade. Assim, cerca de $2^{nH(\mathcal X)}$ blocos típicos concentram quase toda a probabilidade para $n$ grande. A codificação em blocos ao longo de muitos símbolos atinge um comprimento esperado por símbolo arbitrariamente próximo de $H(\mathcal X)$, enquanto qualquer código unicamente decodificável deve ter pelo menos $H(\mathcal X)-\epsilon$ por símbolo para $n$ grande.

## Entropia condicional a partir de tabelas de transição

A partir das contagens empíricas de pares $n_{ij}$ em um total de $N$ observações, a estimativa plug-in estacionária tem somas de linha $n_{i\cdot}$ e entropia conjunta
$$\hat H(X_1,X_2)=\log_2 N-\frac1N\sum_{i,j}n_{ij}\log_2 n_{ij}.$$
A entropia marginal é $\hat H(X_1)=\log_2 N-\frac1N\sum_i n_{i\cdot}\log_2 n_{i\cdot}$, e a estimativa da entropia condicional é a diferença entre elas, $\hat H(X_2\mid X_1)=\hat H(X_1,X_2)-\hat H(X_1)$. Essa é a taxa empírica usada para projetar um código em blocos para a cadeia observada.

## Dedução

Para uma cadeia de Markov estacionária de primeira ordem, a regra da cadeia fornece $H(X_1,\dots,X_n)=H(X_1)+\sum_{i=2}^n H(X_i\mid X_1,\dots,X_{i-1})$. A propriedade de Markov reduz cada termo condicional a $H(X_i\mid X_{i-1})$, e a estacionariedade faz com que todo termo seja igual a $H(X_2\mid X_1)$. Assim,
$$H(X_1,\dots,X_n)=H(\pi)+(n-1)H(X_2\mid X_1).$$
Dividindo por $n$ e fazendo $n\to\infty$, obtém-se a taxa de entropia $H(X_2\mid X_1)=\sum_i\pi_i H(P_{i\cdot})$, que é o limite assintótico de compressão por símbolo.

## Exemplo resolvido

Considere uma fonte de Markov binária estacionária que troca de estado com probabilidade $a=1/4$ a partir do estado 0 e com probabilidade $b=1/2$ a partir do estado 1. A estacionariedade fornece $\pi_0=b/(a+b)=2/3$ e $\pi_1=1/3$. Sua taxa de entropia é
$$H(\mathcal X)=\tfrac23 h_2(1/4)+\tfrac13 h_2(1/2)=\tfrac23(0,811278)+\tfrac13(1)=0,874185\text{ bits por símbolo}.$$
A entropia do primeiro símbolo é $H(\pi)=h_2(1/3)=0,918296$ bits, então um bloco de $n=10$ símbolos tem entropia $0,918296+9(0,874185)=8,785961$ bits. Para uma tabela de transição com contagens 4, 2, 1, 1 em um total de 8, a entropia conjunta é 1,75 bits, a entropia marginal é $h_2(1/4)=0,811278$ bits e a entropia condicional é 0,938722 bits.

## Contraexemplo

A estacionariedade importa. Considere um processo de mistura que seleciona ou a sequência de todos os zeros ou a sequência de todos os uns com probabilidade $1/2$ cada. A marginal de cada símbolo individual é uniforme, com entropia 1 bit, mas a taxa de entropia condicional é zero, pois o próximo símbolo é determinado pelo passado. Esse processo não é ergódico e nenhuma matriz de transição estacionária com mistura positiva o captura; citar $H(X_1)=1$ bit por símbolo como taxa de compressão superestima a taxa em um bit inteiro.

### Erro comum

Um erro comum é usar a média uniforme das entropias das linhas de transição em vez da média ponderada pela distribuição estacionária, o que é incorreto sempre que a cadeia é assimétrica. Outro erro é tratar a entropia de bloco como $n H(X_1)$ para uma fonte de Markov dependente, ignorando a diferença entre entropia marginal e taxa de entropia.

## Conceitos relacionados

Esta aula se baseia em taxa de entropia, regras da cadeia e codificação de fonte de Shannon e se conecta à AEP e à codificação de canal para fontes correlacionadas.
