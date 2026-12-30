# Correspondências de melhor resposta

Uma melhor resposta é a base do raciocínio estratégico: é uma estratégia que maximiza o pagamento de um jogador dada uma crença ou uma ação fixa dos oponentes. Reunir todas as estratégias que maximizam o pagamento em uma aplicação a valores conjuntos dá a correspondência de melhor resposta. Os equilíbrios de Nash são precisamente os perfis que estão na interseção de todas as correspondências de melhor resposta dos jogadores.

## Melhores respostas a uma ação pura do oponente

Contra um perfil puro $s_{-i}$, o conjunto de melhor resposta do jogador $i$ é $\arg\max_{s_i\in S_i}u_i(s_i,s_{-i})$. Para um jogador linha enfrentando a coluna esquerda em um jogo $2\times2$ com pagamentos da coluna esquerda $a$ na linha 1 e $c$ na linha 2, o pagamento da melhor resposta é $\max(a,c)$. Toda ação que atinge o máximo pertence à correspondência de melhor resposta, de modo que empates produzem múltiplas melhores respostas.

## Melhores respostas a uma estratégia mista do oponente

Quando o oponente joga uma estratégia mista, o jogador $i$ compara pagamentos esperados. Se o oponente joga a coluna esquerda com probabilidade $p/100$ e a coluna direita caso contrário, a ação $A$ com pagamentos $(a_1,a_2)$ produz
$$E[A]=\frac{p}{100}a_1+\left(1-\frac{p}{100}\right)a_2.$$
Por exemplo, se $p=50$, $a_1=390$ e $a_2=330$, o pagamento esperado é $(50\cdot390+50\cdot330)/100=360$. A linearidade da esperança significa que o pagamento esperado de cada ação pura é uma média ponderada de seus pagamentos por coluna.

## Limiares de indiferença entre respostas

Se a ação $A$ tem pagamentos $(A_1,A_2)$ e a ação $B$ tem pagamentos $(B_1,B_2)$, com $A$ melhor contra a coluna esquerda e $B$ melhor contra a coluna direita, a indiferença ocorre quando
$$p(A_1-B_1)+(100-p)(A_2-B_2)=0.$$
Resolvendo para a porcentagem $p$, obtém-se
$$p^*=\frac{100(B_2-A_2)}{(A_1-B_1)+(B_2-A_2)}.$$
Acima de $p^*$, a vantagem na coluna esquerda supera a desvantagem na coluna direita e $A$ é a melhor resposta; abaixo dele, $B$ é melhor.

## Definição

Para o jogador $i$ e uma crença $\sigma_{-i}\in\prod_{j\ne i}\Delta(S_j)$, a correspondência de melhor resposta é
$$BR_i(\sigma_{-i})=\arg\max_{s_i\in S_i}\sum_{s_{-i}}\sigma_{-i}(s_{-i})\,u_i(s_i,s_{-i}).$$
Para um perfil puro de oponentes $s_{-i}$, isso se reduz a $\arg\max_{s_i}u_i(s_i,s_{-i})$. Quando o máximo é atingido por várias estratégias, a correspondência é multivalorada.

## Dedução

O pagamento esperado contra um oponente misto de duas colunas é linear nas probabilidades das ações do jogador linha, de modo que o máximo sobre o simplex das estratégias mistas ocorre em uma ação pura, a menos que várias ações puras empatem. Assim, para encontrar $BR_i$, basta comparar o pagamento esperado de cada estratégia pura. Comparar as ações $A$ e $B$ dá a diferença linear
$$\Delta(p)=p(A_1-B_1)+(100-p)(A_2-B_2)/100,$$
que é afim em $p$, de modo que troca de sinal no máximo uma vez e a fórmula do limiar decorre de $\Delta(p)=0$.

## Exemplo resolvido

No jogo
$$\begin{pmatrix}9&1\\3&7\end{pmatrix}$$
o jogador linha enfrenta a coluna esquerda com pagamentos 9 e 3, então a melhor resposta é a linha 1 com pagamento 9. Contra uma coluna mista jogando esquerda com probabilidade 60 por cento, a linha 1 produz $(60\cdot9+40\cdot1)/100=5,8$ e a linha 2 produz $(60\cdot3+40\cdot7)/100=4,6$, então a linha 1 continua sendo a única melhor resposta. O limiar em que elas empatam resolve $60(9-3)+(40)(1-7)$ após dividir por 100: $p(6)+(100-p)(-6)=0$ dá $p=50$ por cento.

## Contraexemplo

Uma estratégia que é melhor resposta a uma crença não precisa ser melhor resposta a outra. Em
$$\begin{pmatrix}5&0\\0&4\end{pmatrix}$$
a linha 1 é melhor quando o jogador coluna joga esquerda com alta probabilidade, enquanto a linha 2 é melhor quando o jogador coluna joga direita com alta probabilidade. Na probabilidade de mistura exata que torna as duas linhas indiferentes, ambas as linhas são melhores respostas, e é por isso que o conjunto de melhor resposta pode ter mais de um elemento.

### Erro comum

Um deslize comum é calcular a média de todos os quatro pagamentos de uma linha quando o oponente não é uniforme, ou esquecer de comparar apenas os pagamentos na coluna que o oponente realmente joga. Pondere cada pagamento de coluna pela probabilidade do oponente de jogar aquela coluna antes de comparar as ações.

## Conceitos relacionados

Esta aula se baseia em Jogos na forma normal e matrizes de pagamento. Ela fornece a base para o Equilíbrio de Nash em estratégias puras.
