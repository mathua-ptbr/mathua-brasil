# Teorema popular para jogos repetidos

O teorema popular caracteriza quais vetores de pagamento podem ser sustentados como equilíbrios de jogos repetidos quando os jogadores são suficientemente pacientes. O conjunto viável é a envoltória convexa dos pagamentos do jogo-estágio, e o conjunto individualmente racional impõe a cota inferior de minmax de cada jogador. Jogadores pacientes podem sustentar muitos resultados cooperativos usando ameaças de punição críveis.

## Pagamentos viáveis e combinações convexas

O conjunto de vetores de pagamento viáveis de um jogo repetido é a envoltória convexa do conjunto finito de perfis de pagamento do jogo-estágio. Uma combinação convexa atribui pesos $p$ e $1-p$ a dois perfis com pagamentos $A$ e $B$, resultando em
$$V=pA+(1-p)B.$$
Por exemplo, pesos de 60 por cento sobre 200 e 40 por cento sobre 50 resultam em $0,6(200)+0,4(50)=140$. A randomização pública ou a média temporal ao longo dos períodos realiza tais combinações convexas.

## Pagamentos médios de longo prazo e ciclos

Um jogo repetido que alterna entre os pagamentos de estágio $a,b,c$ com frações de tempo iguais tem pagamento médio de longo prazo $(a+b+c)/3$. Por exemplo, alternar entre 12, 18 e 24 dá média 18. O teorema popular diz que qualquer pagamento viável estritamente acima dos valores de minmax de todos os jogadores pode ser aproximado ou alcançado quando os fatores de desconto estão suficientemente próximos de um. Os ciclos são uma forma simples de realizar pontos no interior da envoltória convexa sem um mediador.

## Racionalidade individual e valores de minmax

A racionalidade individual exige que o pagamento de equilíbrio de cada jogador seja pelo menos o valor de minmax desse jogador, o menor pagamento que os oponentes podem impor ao jogador. Em um jogo-estágio de soma zero com pagamentos das linhas $\begin{pmatrix}a&b\\c&d\end{pmatrix}$, a cota inferior maximin do jogador 1 é
$$\max\bigl(\min(a,b),\min(c,d)\bigr).$$
Por exemplo, com $\begin{pmatrix}7&3\\5&6\end{pmatrix}$ os mínimos das linhas são 3 e 5, então o valor maximin é 5. Pagamentos abaixo do minmax de um jogador não podem ser impostos porque o jogador poderia desviar-se para garantir mais.

## Definição

Dado um jogo-estágio finito $G$, um vetor de pagamento $v\in\mathbb{R}^N$ é viável se $v$ pertence à envoltória convexa de $\{u(a):a\in\prod_i S_i\}$. Ele é individualmente racional se $v_i\ge\underline{v}_i$ para todo jogador $i$, onde $\underline{v}_i$ é o valor de minmax do jogador $i$ em $G$. Um teorema popular afirma que, sob condições adequadas como monitoramento completo e finitude das ações, todo vetor de pagamento viável e estritamente individualmente racional pode ser sustentado por um equilíbrio perfeito em subjogos de $G^\infty(\delta)$ para todo $\delta$ suficientemente próximo de um.

## Dedução

A viabilidade decorre da média dos perfis de estágio ao longo do tempo: se cada perfil é jogado em uma fração dos períodos, o pagamento médio de longo prazo é a combinação convexa correspondente. A racionalidade individual decorre de um desvio: um jogador pode sempre garantir pelo menos seu valor de minmax em cada período, independentemente das ações dos oponentes, então nenhum equilíbrio pode dar menos. Para a suficiência, construa estratégias de gatilho que jogam um caminho realizando o pagamento-alvo e punem qualquer desvio com um perfil de minmax para o desviante. Quando $\delta\to1$, o ganho de desvio de um período é finito enquanto a perda futura descontada pela punição cresce sem limite em valor normalizado, então existe um limiar finito de $\delta$ para cada alvo.

## Exemplo resolvido

Um jogo-estágio repetido tem três perfis de pagamento puros para o jogador 1: 12, 18 e 24. Um ciclo usando cada perfil por um terço dos períodos tem média de longo prazo $(12+18+24)/3=18$. Se o valor de minmax do jogador 1 é 8, a média 18 é individualmente racional. No entanto, um pagamento-alvo de 5 está abaixo do valor de minmax, então o jogador 1 poderia garantir pelo menos 8 e um alvo de 5 não pode ser um pagamento de equilíbrio. Uma combinação ponderada atribuindo 75 por cento a 24 e 25 por cento a 12 dá 21, outro ponto viável individualmente racional.

## Contraexemplo

O teorema popular exige racionalidade individual. Em um jogo de dois jogadores em que o valor de minmax do jogador 1 é 10, um vetor de pagamento $(8,8)$ pode ser viável como combinação convexa de pagamentos de estágio, mas o jogador 1 pode garantir pelo menos 10 jogando uma estratégia maximin. Portanto, $(8,8)$ não pode ser sustentado por nenhum equilíbrio, independentemente de quão pacientes sejam os jogadores. A viabilidade sozinha não é suficiente.

### Erro comum

Os estudantes às vezes usam apenas os pagamentos puros do jogo-estágio e deixam de considerar as combinações convexas, ou ignoram a cota de minmax e afirmam que toda combinação convexa é impositiva. Verifique tanto a pertinência à envoltória convexa quanto a racionalidade individual, e lembre-se de que a paciência é suficiente para as versões estritas dessas condições.

## Conceitos relacionados

Esta aula baseia-se em Estratégias de gatilho e limiares de paciência.
