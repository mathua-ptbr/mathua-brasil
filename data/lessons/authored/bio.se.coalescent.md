# Coalescente de Kingman e tempo esperado até o ancestral comum

Olhando para trás no tempo, a genealogia de uma amostra de cópias de genes em uma população de Wright-Fisher é descrita pelo coalescente de Kingman. Cada par de linhagens se funde a uma taxa de $1/(2N)$ por geração, independentemente das demais. A partir desse processo estocástico simples, calcula-se o tempo de espera até a primeira fusão, o tempo esperado até o ancestral comum mais recente e o comprimento total dos ramos da genealogia.

## Hipóteses do modelo

Considere uma população neutra haploide ou diploide com tamanho efetivo $N$ e gerações discretas não sobrepostas sob amostragem de Wright-Fisher. No coalescente diploide padrão, um par de linhagens se funde com probabilidade $1/(2N)$ por geração, de modo que seu tempo de espera é geométrico com média $2N$ gerações. Para $k$ linhagens há $\binom{k}{2}$ pares, o que dá uma taxa total de coalescência de $\binom{k}{2}/(2N)$ por geração. Na aproximação de tempo contínuo com $N$ grande, os tempos de espera são exponenciais com média $2N/\binom{k}{2}=\frac{4N}{k(k-1)}$ gerações. A mutação é sobreposta posteriormente à genealogia; o próprio coalescente é neutro, com tamanho populacional constante e sem recombinação.

## Coalescente de Kingman e coalescência de pares

Rastreie $k$ linhagens para trás, uma geração por vez. Cada linhagem escolhe um genitor uniformemente entre $2N$ cópias de genes. Duas linhagens se fundem se escolherem o mesmo genitor, o que ocorre com probabilidade $1/(2N)$ para um par especificado. Há $\binom{k}{2}=k(k-1)/2$ pares, então, para $k$ pequeno em relação a $2N$, a probabilidade de que algum par se funda em uma geração é aproximadamente $\binom{k}{2}/(2N)$ e as coalescências múltiplas são desprezíveis. O tempo de espera para passar de $k$ linhagens para $k-1$ é, portanto, aproximadamente exponencial com média $T_k=\frac{2N}{\binom{k}{2}}=\frac{4N}{k(k-1)}$ gerações. Em unidades de tempo do coalescente de $2N$ gerações, isso é $2/[k(k-1)]$. Para $k=2$, a espera média é $4N/(2\cdot 1)=2N$ gerações.

## Dedução

### Tempo esperado até o ancestral comum mais recente

O tempo até o ancestral comum mais recente (TMRCA) de $n$ linhagens é a soma dos tempos de espera de $k=n$ até $k=2$: $T_{MRCA}=\sum_{k=2}^{n}T_k=\sum_{k=2}^{n}\frac{4N}{k(k-1)}$. Use frações parciais $\frac{1}{k(k-1)}=\frac{1}{k-1}-\frac{1}{k}$ para que a soma seja telescópica: $\sum_{k=2}^{n}\left(\frac{1}{k-1}-\frac{1}{k}\right)=1-\frac{1}{n}=\frac{n-1}{n}$. Portanto, $E[T_{MRCA}]=4N\left(1-\frac{1}{n}\right)$ gerações. Para $n=2$, isso é $2N$; para $n=3$, é $8N/3$; e, quando $n\to\infty$, aproxima-se de $4N$. Acrescentar mais linhagens tem retornos decrescentes, porque a maior parte do tempo de coalescência é gasta esperando que as últimas linhagens se fundam.

## Comprimento total dos ramos e diversidade

O comprimento total dos ramos da árvore do coalescente é obtido ponderando cada intervalo de espera com $k$ ramos. Durante o intervalo com $k$ linhagens, que dura em média $T_k=4N/[k(k-1)]$ gerações, há $k$ ramos, contribuindo com $k\cdot 4N/[k(k-1)]=4N/(k-1)$ ramos-gerações. Somando de $k=2$ a $n$, obtém-se $L_{tot}=4N\sum_{j=1}^{n-1}\frac{1}{j}=4N H_{n-1}$, em que $H_{n-1}$ é o número harmônico. Em um modelo neutro de sítios infinitos, as mutações ocorrem ao longo dos ramos a uma taxa $\mu$ por sítio por geração, ou taxa escalonada $\theta=4N\mu$, de modo que o número esperado de sítios segregantes é proporcional ao comprimento total dos ramos. A diversidade nucleotídica entre pares é igual ao tempo esperado de coalescência entre pares multiplicado pela taxa de mutação; para um par, isso é $2N$ gerações, dando $\pi=4N\mu$ por sítio sob a convenção diploide padrão.

## Exemplo resolvido

Tome $N=1000$ e uma amostra de $n=5$ linhagens. O tempo esperado até a primeira coalescência é $T_5=4N/[5\cdot 4]=4000/20=200$ gerações. O TMRCA esperado é $4N(1-1/5)=4000\cdot 0,8=3200$ gerações. O número harmônico para $n-1=4$ é $H_4=1+1/2+1/3+1/4=2,08333$, então o comprimento total esperado dos ramos é $4\cdot 1000\cdot 2,08333\approx 8333,33$ ramos-gerações. Para comparação, para $n=2$ o comprimento total dos ramos é $4N H_1=4000$ ramos-gerações, enquanto o TMRCA é 2000 gerações, porque dois ramos coexistem por 2000 gerações em média.

## Contraexemplo e limitações

O coalescente de Kingman pressupõe uma população panmítica de Wright-Fisher de tamanho constante e despreza a seleção e a estrutura populacional. Se o tamanho populacional muda ao longo do tempo, as taxas de coalescência mudam e as fórmulas simples com 4N falham; populações em crescimento produzem genealogias com muitas linhagens antigas e ramos externos longos. A recombinação faz com que loci diferentes tenham genealogias diferentes. A seleção distorce as genealogias próximas aos sítios selecionados. Por fim, o coalescente de tempo contínuo é uma aproximação que supõe $n\ll 2N$ e nenhuma fusão múltipla em uma geração, o que falha para amostras de tamanho comparável ao tamanho populacional ou para sucesso reprodutivo do tipo sweepstakes.

### Erro comum

Os estudantes frequentemente escrevem o TMRCA para $n$ linhagens como $2N(1-1/n)$ em vez de $4N(1-1/n)$, ou esquecem o fator de dois entre a convenção haploide $N$ e a diploide $2N$. Outro erro é afirmar que o comprimento total dos ramos é igual ao TMRCA; o comprimento total dos ramos conta todas as $k$ linhagens simultaneamente e cresce mais rápido, chegando a $4N H_{n-1}$. Por fim, podem pensar que acrescentar mais amostras sempre aumenta substancialmente o TMRCA; o TMRCA esperado aumenta de $2N$ para duas linhagens até no máximo $4N$, saturando rapidamente.

## Conceitos relacionados

Esta aula se baseia na deriva de Wright-Fisher e em cadeias de Markov. Ela se conecta à evolução molecular, à filogenética e a testes de seleção natural.
