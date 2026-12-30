# Jogos na forma extensiva e conjuntos de informação

Jogos na forma extensiva descrevem movimentos sequenciais, a ordem em que os jogadores agem e o que cada jogador sabe ao agir. Uma árvore de jogo registra nós, ramos, histórias terminais e pagamentos, enquanto os conjuntos de informação reúnem nós de decisão que um jogador não consegue distinguir. As árvores tornam explícitos o tempo, o compromisso e a informação imperfeita de uma forma que uma matriz na forma normal não consegue.

## Nós, ramos e histórias terminais

Uma árvore de jogo finita tem uma raiz, nós de decisão, nós terminais e arestas direcionadas (ramos). Em uma árvore $b$-ária completa de profundidade $d$, cada nó em profundidade menor que $d$ tem exatamente $b$ filhos, de modo que o número de histórias terminais é $b^d$. Para $b=2$ e $d=3$ há $2^3=8$ histórias terminais. Os caminhos da raiz até as folhas são precisamente as histórias completas nas quais os pagamentos são atribuídos.

## Conjuntos de informação e estratégias dos jogadores

Uma estratégia pura de um jogador especifica uma ação em cada conjunto de informação em que aquele jogador age, incluindo conjuntos de informação que nunca são alcançados sob a estratégia. Se um jogador tem memória perfeita e age em $h$ conjuntos de informação com $a$ ações disponíveis em cada um, o jogador tem $a^h$ estratégias puras. Por exemplo, um jogador que age em três nós com duas ações cada tem $2^3=8$ estratégias puras. Mesmo em um nó que a própria ação anterior do jogador descarta, a estratégia ainda atribui uma ação para que os planos contingentes sejam completos.

## Tamanho da árvore e contagem de arestas

Uma árvore $b$-ária completa de profundidade $d$ tem nós nas profundidades $0,1,\dots,d$ em quantidades $1,b,b^2,\dots,b^d$. Seu número total de arestas é a soma, sobre os nós internos, de seus filhos:
$$E=\sum_{j=0}^{d-1}b\cdot b^j=b\frac{b^d-1}{b-1}.$$
Para $b=3$ e $d=2$ a árvore tem $1+3+9=13$ nós e $3(3^2-1)/2=12$ arestas. A contagem é útil para medir o tamanho da árvore ao avaliar a indução retroativa.

## Definição

Um jogo na forma extensiva com memória perfeita é uma tupla $(N,H,P,(I_i)_{i\in N},(u_i)_{i\in N})$ em que $H$ é um conjunto finito de histórias com uma raiz $\varnothing$, $P$ atribui a cada história não terminal um jogador, os conjuntos de informação $I_i$ particionam as histórias de decisão do jogador $i$ com memória perfeita e $u_i$ associa histórias terminais a pagamentos reais. Uma história terminal é um elemento maximal de $H$. Uma estratégia pura do jogador $i$ seleciona uma ação em cada conjunto de informação em $I_i$.

## Dedução

Comece na raiz com uma história de comprimento zero. A cada passo, cada história na árvore se estende ao longo de um ramo para cada ação disponível. Em uma árvore $b$-ária completa com $d$ movimentos, a contagem de histórias na profundidade $k$ satisfaz $n_0=1$ e $n_{k+1}=b n_k$, logo $n_k=b^k$. As histórias terminais são as $n_d=b^d$ histórias na profundidade $d$. Somar os nós ao longo das profundidades dá a contagem de nós, e somar as arestas a partir dos nós internos dá $b(1+b+\dots+b^{d-1})=b(b^d-1)/(b-1)$.

## Exemplo resolvido

Uma árvore de jogo de entrada com dois jogadores tem uma raiz em que o jogador 1 escolhe Fora ou Entra. Fora termina imediatamente com pagamentos $(2,0)$. Entra leva ao nó do jogador 2, em que o jogador 2 escolhe Lutar ou Acomodar. Lutar termina com $(0,-1)$ e Acomodar termina com $(1,1)$. A árvore tem três histórias terminais, dois nós de decisão e quatro arestas. Se fosse representada como uma árvore binária completa de profundidade 2, as histórias terminais seriam $2^2=4$ e as arestas seriam $2(2^2-1)/(2-1)=6$. O jogador 2 age em um conjunto de informação com duas ações, então o jogador 2 tem $2^1=2$ estratégias puras.

## Contraexemplo

Uma árvore de jogo não é o mesmo objeto que sua matriz na forma normal quando os conjuntos de informação fundem nós. Se um jogador não consegue distinguir dois nós de decisão, uma estratégia pura deve prescrever a mesma ação em ambos os nós; tratá-los como nós separados superestimaria as estratégias. Por exemplo, dois nós indistinguíveis com duas ações cada dão apenas duas estratégias puras, e não $2^2=4$. A memória perfeita também é essencial para igualar estratégias comportamentais e mistas.

### Erro comum

Os estudantes frequentemente contam apenas as histórias terminais que parecem economicamente relevantes e ignoram ramos que nunca são alcançados. Uma estratégia completa deve especificar uma ação em cada conjunto de informação, e uma árvore inclui todos os ramos prescritos mesmo que o jogo de equilíbrio nunca os alcance.

## Conceitos relacionados

Esta aula se baseia em Jogos na forma normal e matrizes de pagamento e em Árvores e árvores geradoras. Ela fornece a base para Indução retroativa em jogos de informação perfeita, Memória perfeita e o teorema da equivalência de Kuhn e Jogos de sinalização e a educação de Spence.
