# Decomposição LU

**Decomposição LU:** $A = LU$ com $L$ triangular inferior unitária e $U$ triangular superior. Ela resolve $Ax = b$ como dois sistemas triangulares: $Ly = b$ para frente, depois $Ux = y$ para trás. Precisa de pivôs principais não nulos (caso contrário, permute: $PA = LU$).

A fatoração é a eliminação de Gauss com os multiplicadores mantidos. Cada passo de eliminação subtrai um múltiplo de uma linha pivô das linhas abaixo dela, e esses múltiplos são exatamente as entradas de $L$: a matriz registra o que a eliminação fez, de modo que $LU$ reconstrói $A$. A recompensa é que a parte cara é feita uma única vez. Eliminar custa cerca de $n^{3}/3$ operações, e resolver um sistema triangular custa cerca de $n^{2}$; assim, uma fatoração reutilizada para $m$ lados direitos custa $n^{3}/3 + mn^{2}$, enquanto inverter custaria $n^{3}$ por lado.

## Resolvido: resolver via Ly=b, Ux=y

Tome $L = [[1,0],[2,1]]$, $b = [1,3]$:
1. Para frente: $y_1 = 1$, então $2\cdot 1 + y_2 = 3$ dá $y_2 = 1$.
2. Logo $y = [1, 1]$: a substituição para frente lê de cima para baixo.
3. Depois $Ux = y$ resolve de baixo para cima da mesma forma.

Assim, sistemas triangulares nunca precisam de eliminação; a substituição percorre diretamente.

Um caso $3\times3$ mostra de onde vêm os multiplicadores. Com

$$A = \begin{pmatrix}1&2&3\\4&5&6\\7&8&10\end{pmatrix},$$

a eliminação subtrai 4 vezes a linha 1 da linha 2 e 7 vezes a linha 1 da linha 3, depois 2 vezes a nova linha 2 da linha 3. Os multiplicadores são lidos à medida que são usados, então

$$L = \begin{pmatrix}1&0&0\\4&1&0\\7&2&1\end{pmatrix}, \qquad U = \begin{pmatrix}1&2&3\\0&-3&-6\\0&0&1\end{pmatrix},$$

e multiplicar de volta retorna $A$ linha por linha: a linha 2 de $LU$ é $4\cdot(1,2,3) + (0,-3,-6) = (4,5,6)$, e a linha 3 é $7\cdot(1,2,3) + 2\cdot(0,-3,-6) + (0,0,1) = (7,8,10)$.

Para $b = (1,2,3)$ as duas resoluções são curtas. Para frente, $Ly=b$:

$$y_1 = 1, \qquad 4y_1 + y_2 = 2 \Rightarrow y_2 = -2, \qquad 7y_1 + 2y_2 + y_3 = 3 \Rightarrow y_3 = 0.$$

Para trás, $Ux = y$:

$$x_3 = 0, \qquad -3x_2 - 6x_3 = -2 \Rightarrow x_2 = \tfrac{2}{3}, \qquad x_1 + 2x_2 + 3x_3 = 1 \Rightarrow x_1 = -\tfrac{1}{3}.$$

Substituir de volta em $A$ confirma: a primeira linha dá $-1/3 + 4/3 = 1$, a segunda $-4/3 + 10/3 = 2$, a terceira $-7/3 + 16/3 = 3$. A vantagem não é que a resposta seja mais bonita que a da eliminação, mas que os mesmos $L$ e $U$ agora resolvem qualquer outro $b$ pelo preço de duas substituições.

## Resolvido: det a partir de U

Com $L$ unitária e $U$ diagonal $(2, 3)$:
1. $\det(L) = 1$ (diagonal unitária).
2. $\det(U) = 2 \cdot 3 = 6$.
3. Logo $\det(A) = 6$: o determinante é o produto da diagonal de $U$, sem necessidade de expansão.

Assim, a LU decompõe o cálculo do determinante em uma leitura direta da diagonal.

A identidade por trás disso é $\det(A)=\det(L)\det(U)$. O determinante de uma matriz triangular é o produto de sua diagonal, e a diagonal de $L$ é toda de uns por construção, então $\det(A)$ é o produto da diagonal de $U$. O exemplo $3\times3$ acima tem $U$ com diagonal $(1,-3,1)$, então $\det(A) = -3$; expandir pela primeira linha dá $1(50-48) - 2(40-42) + 3(32-35) = 2 + 4 - 9 = -3$, o que confere.

Um aviso: um determinante igual a zero aparece como um zero na diagonal de $U$, e esse é exatamente o caso em que a fatoração sem pivoteamento falhou. O determinante ainda está definido, a matriz é singular, mas a eliminação parou, então o valor tem de vir de uma fatoração com uma permutação, em que entra o sinal de $\det(P)$: $\det(PA)=\det(P)\det(A)$.

## Pivoteamento

Pivôs principais nulos exigem trocas de linhas: $PA = LU$ com uma permutação $P$. O pivoteamento parcial (maior pivô disponível) é o padrão estável.

Um pivô nulo não significa que a matriz é singular. Para $A = [[0,1],[1,0]]$ o primeiro pivô é 0, mas $A$ é sua própria inversa; trocar as linhas primeiro fornece a fatoração, e registrar a troca em $P$ mantém a identidade $PA=LU$ verdadeira.

O pivoteamento parcial faz mais do que evitar o zero: ele mantém os multiplicadores com valor absoluto no máximo 1, ao escolher a maior entrada disponível na coluna como pivô. Essa cota é o que controla o erro. Sem ela, um pivô pequeno produz um multiplicador grande, e a subtração que se segue cancela a maior parte dos algarismos significativos das linhas que ela toca. A ilustração clássica é $A=\begin{pmatrix}10^{-20}&1\\1&1\end{pmatrix}$: eliminar sem troca multiplica por $10^{20}$ e destrói a segunda linha em precisão dupla, enquanto trocar primeiro mantém todo multiplicador igual a 1.

O risco residual é o crescimento: o pivoteamento parcial limita os multiplicadores, mas não o tamanho das entradas que a eliminação cria, e o fator de crescimento é do que depende uma cota de erro no pior caso. Na prática, ele é pequeno para quase toda matriz, e é por isso que o pivoteamento parcial, e não o pivoteamento completo, é o padrão em toda biblioteca numérica; o pivoteamento completo busca tanto em linhas quanto em colunas e fica reservado para matrizes sabidamente adversariais.
