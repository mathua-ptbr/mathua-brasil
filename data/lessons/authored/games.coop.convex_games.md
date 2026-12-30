# Jogos cooperativos convexos supermodulares

Jogos cooperativos convexos satisfazem retornos crescentes de cooperação: adicionar um jogador a uma coalizão maior contribui pelo menos tanto quanto adicionar o mesmo jogador a uma coalizão menor. A supermodularidade implica que o núcleo é não vazio e que o valor de Shapley está no núcleo. Jogos convexos, portanto, combinam propriedades de estabilidade atraentes com uma regra de alocação computável.

## Supermodularidade e contribuições marginais

Um jogo de utilidade transferível (TU) é convexo ou supermodular se, para todas as coalizões $S\subseteq T$ e jogadores $i\notin T$,
$$v(S\cup\{i\})-v(S)\le v(T\cup\{i\})-v(T).$$
Para o jogo quadrático $v(S)=a|S|+b|S|^2$ com $b\ge0$, adicionar um jogador a uma coalizão de tamanho $k$ contribui com
$$a+b\bigl((k+1)^2-k^2\bigr)=a+b(2k+1).$$
Isso aumenta com $k$, confirmando a convexidade. Por exemplo, com $a=5$, $b=3$ e $k=2$, a contribuição marginal é $5+3(5)=20$; adicionar o mesmo jogador a uma coalizão de tamanho 3 contribuiria com $5+3(7)=26$.

## Valor de Shapley de um jogo quadrático convexo

No jogo convexo de $n$ jogadores $v(S)=a|S|+b|S|^2$ com $b\ge0$, o valor de Shapley de cada jogador é
$$\phi_i=a+bn.$$
Como as marginais aumentam com o tamanho da coalizão, a média de $a+b(2k+1)$ sobre $k=0,\dots,n-1$ é $a+bn$. Por exemplo, com $a=8$, $b=2$ e $n=5$, cada jogador recebe $8+2(5)=18$. Somando sobre os jogadores, obtém-se $n(a+bn)=an+bn^2=v(N)$, consistente com a eficiência. O valor de Shapley está no núcleo de um jogo convexo.

## Excedente de coalizão no núcleo

Sob a alocação de Shapley $x_i=a+bn$, uma coalizão $S$ de tamanho $k$ recebe $k(a+bn)$, enquanto seu próprio valor é $a k+b k^2$. O excedente é
$$x(S)-v(S)=k(a+bn)-(ak+bk^2)=bk(n-k)\ge0.$$
Por exemplo, com $b=3$, $n=7$ e $k=4$, o excedente é $3(4)(3)=36$. Excedente não negativo para toda coalizão significa que o valor de Shapley está no núcleo, o que é uma propriedade geral dos jogos convexos. A igualdade ocorre apenas para a coalizão vazia, para a grande coalizão ou quando $b=0$.

## Definição

Um jogo de utilidade transferível (TU) $v$ é convexo (supermodular) se, para todos os $S,T\subseteq N$,
$$v(S\cup T)+v(S\cap T)\ge v(S)+v(T),$$
equivalentemente $v(S\cup\{i\})-v(S)\ge v(T\cup\{i\})-v(T)$ sempre que $S\subseteq T$ e $i\notin T$, a menos do subconjunto apropriado. Para jogos convexos, a contribuição marginal de um jogador é não decrescente à medida que a coalizão cresce. Um exemplo paramétrico padrão é $v(S)=a|S|+b|S|^2$ com $b\ge0$.

## Dedução

Para $v(S)=a|S|+b|S|^2$, tome $|S|=k$ e um jogador $i\notin S$. Então $|S\cup\{i\}|=k+1$, logo
$$v(S\cup\{i\})-v(S)=a+b\bigl((k+1)^2-k^2\bigr)=a+b(2k+1).$$
Se $S\subseteq T$, então $|S|\le|T|$, e com $b\ge0$ a expressão $a+b(2|S|+1)\le a+b(2|T|+1)$ confirma a supermodularidade. Em uma permutação aleatória, o número de predecessores do jogador $i$ é uniformemente distribuído sobre $0,\dots,n-1$; a média de $2k+1$ sobre esses valores é $n$, então o valor de Shapley é igual a $a+bn$. Para uma coalizão de tamanho $k$, a diferença entre seus recebimentos de Shapley e seu valor isolado é $k(a+bn)-(ak+bk^2)=bk(n-k)$, que é não negativa para $0\le k\le n$.

## Exemplo resolvido

Considere o jogo de cinco jogadores $v(S)=4|S|+3|S|^2$. A contribuição marginal de um jogador que se junta a uma coalizão de tamanho 2 é $4+3(5)=19$, enquanto juntar-se a uma coalizão de tamanho 4 contribui com $4+3(9)=31$, ilustrando retornos crescentes. O valor de Shapley de cada jogador é $4+3(5)=19$, e a saída $5(19)=95$ é igual a $v(N)=4(5)+3(25)=20+75=95$. Uma coalizão de três jogadores recebe 57 sob a alocação de Shapley, enquanto seu valor isolado é $4(3)+3(9)=39$, deixando um excedente de $18=3(3)(5-3)$.

## Contraexemplo

Um jogo com contribuições marginais decrescentes não é convexo. Tome um jogo de três jogadores de compartilhamento de custos em que $v(\{i\})=0$, cada par tem valor 10 e a grande coalizão tem valor 15. Adicionar um jogador a um par de tamanho 2 contribui com $15-10=5$, enquanto adicionar um jogador a um conjunto unitário contribui com $10-0=10$, então as contribuições marginais diminuem e a supermodularidade falha. Em um jogo não convexo como esse, o valor de Shapley pode não estar no núcleo, mesmo que o núcleo seja não vazio.

### Erro comum

Os estudantes às vezes verificam apenas $b\ge0$ sem verificar a desigualdade marginal, ou confundem a fórmula do excedente $bk(n-k)$ com o pagamento total de uma coalizão. Mantenha o valor isolado e os recebimentos de Shapley separados ao verificar as restrições do núcleo.

## Conceitos relacionados

Esta aula baseia-se em Valor de Shapley e contribuições marginais e em Imputações e o núcleo de um jogo coalizional.
