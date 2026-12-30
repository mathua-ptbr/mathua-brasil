# Dominância estrita e equilíbrios em estratégias dominantes

A dominância estrita é a justificativa mais forte para escolher uma estratégia sem saber nada sobre os oponentes. Quando uma estratégia produz um pagamento estritamente maior do que outra contra todo perfil possível de oponentes, nenhuma crença sobre os oponentes pode tornar a estratégia pior ótima. A eliminação iterada de estratégias estritamente dominadas então aguça a previsão de um jogo sem exigir crenças de equilíbrio.

## Estratégias estritamente dominantes

A estratégia $s_i$ do jogador $i$ domina estritamente $s_i'$ quando
$$u_i(s_i,s_{-i})>u_i(s_i',s_{-i})\quad\text{para todo }s_{-i}\in S_{-i}.$$
No caso de duas colunas, se $B$ paga $b_1$ à esquerda e $b_2$ à direita, uma estratégia constante $A$ com pagamento $x$ domina estritamente $B$ precisamente quando $x>\max(b_1,b_2)$. O menor inteiro $x$ é então $\max(b_1,b_2)+1$. Uma estratégia que domina estritamente todas as outras estratégias é estritamente dominante.

## Eliminação de estratégias estritamente dominadas

Se uma estratégia é estritamente dominada, ela nunca pode fazer parte de uma melhor resposta, então removê-la não elimina nenhum equilíbrio de Nash puro ou misto. Após remover uma linha estritamente dominada e uma coluna estritamente dominada de um jogo $m\times n$, o jogo reduzido tem $(m-1)(n-1)$ perfis puros. Iterar essa operação é chamado de eliminação iterada de estratégias estritamente dominadas. Sob finitude, o conjunto sobrevivente não depende da ordem em que as estratégias estritamente dominadas são removidas.

## Equilíbrios em estratégias dominantes e diferenças de pagamento

Um perfil $s^*$ é um equilíbrio em estratégias dominantes se cada $s_i^*$ é uma estratégia dominante, e não apenas uma melhor resposta a $s_{-i}^*$. Suponha que a linha $B$ pague $b_1$ à esquerda e $b_2$ à direita, enquanto a linha $A$ pague exatamente $d_1$ a mais à esquerda e $d_2$ a mais à direita. Então os dois pagamentos de $A$ são $b_1+d_1$ e $b_2+d_2$, e sua soma é $b_1+b_2+d_1+d_2$. Um equilíbrio em estratégias dominantes, quando existe, sobrevive a toda ordem de eliminação e é único.

## Definição

Para o jogador $i$, a estratégia $s_i\in S_i$ domina estritamente $s_i'\in S_i$ se, para todo $s_{-i}\in S_{-i}$,
$$u_i(s_i,s_{-i})>u_i(s_i',s_{-i}).$$
A estratégia $s_i$ é estritamente dominante se domina estritamente todas as outras estratégias em $S_i$. Um perfil de estratégias puras $s^*$ é um equilíbrio em estratégias dominantes quando cada $s_i^*$ é estritamente dominante para o jogador $i$.

## Dedução

Fixe uma estratégia $s_i'$ e seja $s_i$ tal que $u_i(s_i,s_{-i})\ge u_i(s_i',s_{-i})$ para todo $s_{-i}$, com desigualdade estrita pelo menos uma vez. Para qualquer estratégia mista $\sigma_{-i}$ com suporte completo, tomar esperanças preserva a desigualdade estrita, então $s_i$ produz pagamento esperado estritamente maior do que $s_i'$. Logo, nenhuma melhor resposta pode atribuir probabilidade positiva a $s_i'$. Repetir esse argumento para toda estratégia estritamente dominada prova que eliminá-las preserva todos os equilíbrios e todas as estratégias racionalizáveis.

## Exemplo resolvido

No jogo
$$\begin{pmatrix}6&5\\2&3\end{pmatrix}$$
para o jogador da linha, a linha 1 domina estritamente a linha 2 porque $6>2$ e $5>3$. O jogador da linha, portanto, escolhe a linha 1 sem conhecer a ação do jogador da coluna. Se, em vez disso, a linha 2 pagasse $b_1=2$ e $b_2=3$ e a linha 1 pagasse $d_1=4$ a mais à esquerda e $d_2=2$ a mais à direita, então a linha 1 pagaria 6 e 5, cuja soma é 11, e a linha 1 dominaria estritamente a linha 2.

## Contraexemplo

Duas estratégias podem ser cada uma a melhor resposta a alguma ação do oponente sem que nenhuma domine a outra. Em
$$\begin{pmatrix}4&0\\0&3\end{pmatrix}$$
para o jogador da linha, a linha 1 é melhor após esquerda, enquanto a linha 2 é melhor após direita, então nenhuma linha domina a outra. Além disso, a dominância fraca não justifica a mesma eliminação estrita: se uma estratégia é apenas pelo menos tão boa e igual em algumas colunas, eliminá-la pode remover equilíbrios.

### Erro comum

Os estudantes frequentemente declaram uma estratégia dominante após verificá-la contra apenas uma ação do oponente, ou confundem um equilíbrio de Nash com um equilíbrio em estratégias dominantes. A dominância exige comparação contra todo perfil possível de oponentes, enquanto o equilíbrio de Nash exige apenas ser uma melhor resposta ao perfil de equilíbrio dos outros.

## Conceitos relacionados

Esta aula se baseia em Jogos na forma normal e matrizes de pagamento. Ela fornece a base para Dominância fraca e eliminação iterada.
