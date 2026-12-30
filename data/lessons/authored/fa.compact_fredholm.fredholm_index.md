# Índice de Fredholm

O índice de Fredholm de um operador de Fredholm é a diferença inteira entre as dimensões do seu núcleo e do seu conúcleo. Ele é estável sob perturbações compactas e deformações contínuas, aditivo sob composição e calculável a partir de sequências exatas.

## Definição e fórmula núcleo-conúcleo

Seja $T:X\to Y$ um operador de Fredholm entre espaços de Banach. Seu **índice de Fredholm** é o inteiro $\operatorname{index}(T)=\dim\ker T-\dim\operatorname{coker}T$, onde $\operatorname{coker}T=Y/\operatorname{ran}T$. Ambas as dimensões são finitas, então a diferença é um inteiro bem definido. Para um operador de Fredholm com $\dim\ker T=a$ e $\dim\operatorname{coker}T=b$ o índice é $a-b$; com $a=11$ e $b=4$ ele é 7. Se $T:V\to W$ é uma aplicação linear entre espaços de dimensão finita com $\dim V=m$, $\dim W=n$ e posto $r$, então o teorema do núcleo e da imagem dá $\dim\ker T=m-r$ e $\dim\operatorname{coker}T=n-r$. Logo $\operatorname{index}(T)=(m-r)-(n-r)=m-n$, independente do posto $r$. Com $m=12$, $n=8$ e $r=5$ o índice é 4. Todo operador de dimensão finita é de Fredholm, e seu índice é zero exatamente quando $\dim V=\dim W$.

## Aditividade e invariância

O índice é aditivo sob composição: se $S:X\to Y$ e $T:Y\to Z$ são de Fredholm então $\operatorname{index}(TS)=\operatorname{index}(S)+\operatorname{index}(T)$. Para uma soma direta $S\oplus T$ o índice é a soma dos índices, e para o deslocamento unilateral $S$ em $\ell^2$ a potência $S^k$ tem índice $-k$; para $k=7$ isso é $-7$.

## Teorema

Se $K$ é compacto então $\operatorname{index}(T+K)=\operatorname{index}(T)$ para todo $T$ de Fredholm.

### Esboço da demonstração

**Esboço da demonstração:** a sequência exata $0\to\ker S\to\ker TS\to\ker T\to\operatorname{coker}S\to\operatorname{coker}TS\to\operatorname{coker}T\to0$ telescopa as dimensões alternadas para a aditividade. Para perturbações compactas, o caminho $t\mapsto T+tK$ permanece no conjunto aberto dos operadores de Fredholm para $t\in[0,1]$, e o índice é localmente constante ali porque o fibrado quociente dos conúcleos é localmente trivial.

## Exemplo resolvido

O produto de operadores com índices $a=-4$ e $b=9$ tem índice 5.

## Dimensão do conúcleo a partir do índice

Como $\operatorname{index}(T)=\dim\ker T-\dim\operatorname{coker}T$, quaisquer duas das três grandezas determinam a terceira. Se $\dim\ker T=a$ e $\operatorname{index}(T)=c$ então $\dim\operatorname{coker}T=a-c$. Com $a=10$ e $c=-3$ o conúcleo tem dimensão 13. Essa relação é útil quando a alternativa de Fredholm calcula a dimensão do núcleo e a invariância por homotopia calcula o índice; a dimensão do conúcleo então segue sem resolver a equação adjunta. A convenção de sinal também deixa claro que um índice positivo significa que o núcleo é maior que o conúcleo, como para o deslocamento adjunto $S^*$ onde o índice é $+1$. Inverter a convenção muda todos os sinais e quebra a relação adjunta $\operatorname{index}(T^*)=-\operatorname{index}(T)$.

## Contraexemplo

O operador identidade $I$ em $\ell^2$ tem índice 0, enquanto o deslocamento unilateral $S$ é de Fredholm com índice $-1$. Escrever $S=I+(S-I)$ exibe $S$ como uma perturbação limitada de $I$ por $S-I$, então uma perturbação limitada geral pode alterar o índice de Fredholm. Isso não contradiz a invariância sob perturbação compacta porque $S-I$ não é compacto; de fato, $S$ é uma isometria em um espaço de dimensão infinita e $S-I$ tem espectro essencial intersectando a circunferência unitária.

### Erro comum

Inverter o sinal na definição de índice, ou pensar que toda perturbação limitada preserva o índice. Apenas perturbações compactas e deformações contínuas na norma dentro do conjunto de Fredholm preservam o índice; uma perturbação limitada geral pode alterar tanto o caráter de Fredholm quanto o índice.

## Conceitos relacionados

Esta aula se apoia em operadores de Fredholm e sequências exatas de espaços vetoriais. Ela prepara a teoria do índice de Toeplitz, o fluxo espectral e o teorema do índice de Atiyah-Singer.
