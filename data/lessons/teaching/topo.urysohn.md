# Lema de Urysohn

**Lema de Urysohn:** Em um espaço normal $X$, para conjuntos fechados disjuntos $A,B$ existe uma função contínua $f:X\to[0, 1]$ com $f=0$ em $A$ e $f=1$ em $B$. Espaços normais possuem funções contínuas suficientes para separar conjuntos fechados numericamente.

## Resolvido: separando dois pontos na reta

Separe $A=\{0\}$ e $B=\{1\}$ em $\mathbb{R}$:

1. Em [0, 1] defina $f(x)=x$: então $f(0)=0$ e $f(1)=1$ conforme exigido.
2. Estenda constantemente: $f=0$ à esquerda de 0 e $f=1$ à direita de 1, mantendo a continuidade nas junções.
3. O resultado é contínuo em toda a reta $\mathbb{R}$ com os valores prescritos exatos.

Assim, o lema vale aqui por uma fórmula explícita; a normalidade garante que tais funções existam em geral.

## Resolvido: a fórmula métrica

Construa o separador em qualquer espaço métrico com distância $d$:

1. Defina $g(x)=d(x, A)/(d(x, A)+d(x, B))$; o denominador nunca se anula, pois $A,B$ são disjuntos e fechados.
2. Em $A$ o numerador é 0, logo $g=0$; em $B$ o segundo termo é 0, logo $g=1$.
3. Funções distância são contínuas, portanto $g$ é contínua em todo o espaço $X$.

Assim, espaços métricos são normais com folga: a razão de distâncias escreve diretamente a função de Urysohn.

## Quando a separação falha

Tente separar em um espaço não normal:

1. A normalidade significa que conjuntos fechados disjuntos admitem, antes de tudo, vizinhanças abertas disjuntas.
2. Sem essas vizinhanças não há espaço para acomodar os valores de transição entre 0 e 1.
3. Portanto o lema pode falhar fora de espaços normais: a normalidade é a hipótese exata.

Assim, o lema de Urysohn caracteriza o cenário: espaços normais são exatamente aqueles em que conjuntos fechados podem ser separados por funções contínuas.
