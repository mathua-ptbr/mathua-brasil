# Dominância fraca e eliminação iterada

A dominância fraca relaxa a desigualdade estrita para desigualdade fraca em todos os casos, com melhora estrita em pelo menos uma contingência. Ela captura estratégias que nunca são melhores para um jogador, mas podem ser estritamente melhores em circunstâncias específicas. A eliminação iterada de estratégias fracamente dominadas pode estreitar o conjunto de equilíbrios, mas, ao contrário da eliminação estrita, seu resultado pode depender da ordem de eliminação e pode remover equilíbrios de Nash.

## Definição de dominância fraca e empates na fronteira

A estratégia $s_i$ do jogador $i$ domina fracamente $s_i'$ se
$$u_i(s_i,s_{-i})\ge u_i(s_i',s_{-i})\quad\text{para todo }s_{-i},\qquad u_i(s_i,s_{-i})>u_i(s_i',s_{-i})\ \text{para algum }s_{-i}.$$
Se $B$ paga $b_1$ à esquerda e $d$ a mais à direita, de modo que o pagamento à direita é $b_1+d$, então uma estratégia constante que paga $x$ domina fracamente $B$ na fronteira $x=b_1+d$. Para $x$ menor, a estratégia é pior à direita, e para $x$ maior, ela é ainda mais forte.

## Eliminação iterada de estratégias fracamente dominadas

Como uma estratégia fracamente dominada ainda pode ser uma melhor resposta a alguma crença, eliminá-la pode remover um equilíbrio de Nash. O procedimento é, portanto, usado como um refinamento de equilíbrio, frequentemente chamado de eliminação iterativa de estratégias fracamente dominadas, e a ordem de eliminação importa. Se $r$ linhas e $c$ colunas são eliminadas de um jogo $m\times n$, o número de perfis puros sobreviventes é $(m-r)(n-c)$; para uma de cada, é $(m-1)(n-1)$.

## Dominância fraca e contagens de vantagem estrita

A dominância fraca divide as ações do oponente em empates e vitórias estritas. Se a estratégia $A$ domina fracamente $B$ em $q$ ações do oponente, empatando em $t$ delas e vencendo estritamente $B$ nas ações restantes, então o número de vitórias estritas é $q-t$ e necessariamente pelo menos um. Essa contagem é útil ao verificar uma afirmação de dominância em uma tabela maior, porque cada entrada deve satisfazer uma das duas relações.

## Definição

A estratégia $s_i$ domina fracamente $s_i'$ se $u_i(s_i,s_{-i})\ge u_i(s_i',s_{-i})$ para todo $s_{-i}\in S_{-i}$ e existe pelo menos um $s_{-i}$ para o qual a desigualdade é estrita. Uma estratégia é fracamente dominante se domina fracamente todas as outras estratégias puras. A condição de estritude exclui duplicatas triviais que são equivalentes em pagamento em todos os casos.

## Dedução

A definição é pontual sobre os perfis do oponente. Dadas duas estratégias, forme a diferença de pagamento $\Delta(s_{-i})=u_i(s_i,s_{-i})-u_i(s_i',s_{-i})$. A dominância fraca vale exatamente quando $\Delta(s_{-i})\ge0$ para todo $s_{-i}$ e $\Delta(s_{-i})>0$ em algum ponto. Por exemplo, se $s_i$ paga $(x,x)$ contra duas ações e $s_i'$ paga $(b_1,b_1+d)$, então $\Delta$ é $(x-b_1,x-b_1-d)$. Ambas as componentes são não negativas exatamente quando $x\ge b_1+d$, e em $x=b_1+d$ a primeira componente é $d>0$, de modo que a estritude vale na coluna da esquerda.

## Exemplo resolvido

Considere o jogo
$$\begin{pmatrix}3&2\\1&2\end{pmatrix}.$$
A linha 1 domina fracamente a linha 2 porque $3>1$ à esquerda e $2=2$ à direita. A linha 1 não é estritamente dominante no sentido estrito sobre a coluna da direita, então a igualdade importa. Após eliminar a linha 2 fracamente dominada, o jogo reduzido de uma linha tem dois perfis. Se o jogo original tivesse $m=6$ linhas e $n=5$ colunas e uma linha fracamente dominada e uma coluna fracamente dominada fossem eliminadas, restariam $(6-1)(5-1)=20$ perfis.

## Contraexemplo

A dependência da ordem é real. Em
$$\begin{pmatrix}2&2\\(2&1)\end{pmatrix}$$
para o jogador das linhas, a linha 1 domina fracamente a linha 2. Mas se a coluna 1 domina fracamente a coluna 2, eliminar a linha 2 primeiro deixa ambas as colunas empatadas na linha 1, após o que qualquer coluna pode ser eliminada com pagamentos sobreviventes diferentes. No jogo de par ou ímpar, eliminar uma estratégia que empata em uma coluna mas perde na outra seria inválido, porque a dominância fraca exige nunca ser pior.

### Erro comum

Os estudantes às vezes aceitam uma estratégia como fracamente dominante quando ela é estritamente melhor em uma coluna e estritamente pior em outra, ou esquecem que a dominância fraca exige pelo menos uma desigualdade estrita. Verifique sempre as duas condições em todas as ações do oponente; igualdade em todos os casos é equivalência de pagamento, não dominância.

## Conceitos relacionados

Esta aula se baseia em Dominância estrita e equilíbrios de estratégia dominante.
