# Espaços de Fréchet

Um espaço de Fréchet é um espaço vetorial topológico localmente convexo, metrizável e completo. Esses espaços preservam geometria convexa suficiente para as ferramentas de Hahn-Banach e de categoria de Baire, ao mesmo tempo que admitem famílias enumeráveis de seminormas que nenhuma norma única consegue dominar, como as seminormas das derivadas em funções suaves.

## Famílias enumeráveis de seminormas e métricas invariantes por translação

Seja $X$ um espaço vetorial com uma família enumerável de seminormas $\{p_k\}_{k\ge1}$ que separa pontos. A topologia gerada pelas $p_k$ é de Hausdorff e primeiro enumerável.

## Teorema

Uma métrica invariante por translação que a induz é $d(x,y)=\sum_{k=1}^{\infty}2^{-k}\min(1,p_k(x-y))$. Os pesos $2^{-k}$ fazem a série convergir, e o mínimo limita cada termo a 1.

### Esboço da demonstração

Para todo $\varepsilon>0$ existem finitos $k$ e um $\delta>0$ tais que $\max_{k\le K}p_k(x-y)<\delta$ implica $d(x,y)<\varepsilon$ e, reciprocamente, $d(x,y)<2^{-K-1}\varepsilon$ força $p_k(x-y)<\varepsilon$ para $k\le K$. Assim, a métrica e a topologia das seminormas têm as mesmas sequências convergentes e as mesmas vizinhanças da origem.

## Completude e a métrica de Fréchet

Um espaço de Fréchet é um espaço localmente convexo cuja topologia provém de uma família enumerável de seminormas que separa pontos e que é **completo** para a métrica resultante. A completude é um enunciado com quantificadores: para toda sequência de Cauchy $(x_n)$ e para todo $k$ e todo $\varepsilon>0$ existe $N=N(k,\varepsilon)$ tal que $p_k(x_m-x_n)<\varepsilon$ para todos $m,n\ge N$, e deve existir $x\in X$ com $p_k(x_n-x)\to0$ para todo $k$. Os pesos em $d$ não alteram quais sequências são de Cauchy, porque as $p_k$ definem a mesma uniformidade. Se $p_k=1$ para $k=1,\dots,N$ e $p_k=0$ para $k>N$, então $d(x,y)=\sum_{k=1}^N 2^{-k}=1-2^{-N}$, logo $2^N d(x,y)=2^N-1$. Esse cálculo de escala é uma verificação rápida de que a soma ponderada é de fato uma métrica limitada.

## Seminormas das derivadas em funções suaves

Em $C^\infty([0,1])$ as seminormas $p_k(f)=\sup_{t\in[0,1]}|f^{(k)}(t)|$ para $k\ge0$ separam pontos e geram uma topologia localmente convexa, metrizável e completa. Para um monômio $f(t)=t^d$ com $d\ge k$ a $k$-ésima derivada é $d!/(d-k)!\,t^{d-k}$, logo $p_k(f)=d!/(d-k)!$.

## Exemplo resolvido

Para $d=7$ e $k=2$ isso dá $7\cdot6=42$; para $d=12$ e $k=2$ dá 132. No espaço de sequências $s$ com $p_k(x)=\sum_{i=1}^k|x_i|$, um vetor $x=(4,-2,9)$ fornece $p_3(x)=4+2+9=15$. Esses exemplos mostram como cada $p_k$ mede um estágio finito diferente de regularidade ou de crescimento das coordenadas.

## Contraexemplo

A família $p_k(x_1,x_2)=|x_1|$ para todo $k\ge1$ em $\mathbb{R}^2$ não separa pontos, pois $p_k(0,1)=0$ para todo $k$. A função induzida $d$ é uma pseudométrica, não uma métrica, e $(\mathbb{R}^2,\tau)$ não é de Hausdorff. Separar pontos é, portanto, uma hipótese genuína na definição de espaço de Fréchet.

### Erro comum

Acreditar que toda família enumerável de seminormas define um espaço de Fréchet sem verificar a separação e a completude. O espaço dos polinômios com a norma do supremo em $[0,1]$ é metrizável e localmente convexo, mas seu completamento inclui limites como $e^t$ que não são polinômios, de modo que o próprio espaço não é completo.

## Conceitos relacionados

Esta aula se apoia em Seminormas e gauges, espaços métricos completos e espaços de Banach. Ela prepara funções teste, espaços de distribuições e as construções de limite projetivo na análise localmente convexa.
