# Transformações de similaridade e formas canônicas controláveis

Uma transformação de similaridade altera as coordenadas de estado sem mudar o comportamento entrada-saída nem os autovalores do sistema. Ela pode colocar uma realização em formas canônicas, como a forma companheira observável ou controlável, que expõem diretamente os coeficientes do polinômio. Invariantes como traço, determinante e polinômio característico identificam classes de similaridade e detectam erros de modelagem.

## Definição

Duas realizações em espaço de estados estão relacionadas pela transformação de similaridade $x=T\tilde{x}$ com matriz invertível $T$ quando $\tilde{A}=T^{-1}AT$, $\tilde{B}=T^{-1}B$, $\tilde{C}=CT$ e $\tilde{D}=D$. O polinômio característico $\det(sI-A)$ e a matriz de transferência $C(sI-A)^{-1}B+D$ permanecem inalterados. Para um polinômio mônico $s^n+a_{n-1}s^{n-1}+\cdots+a_0$, a matriz companheira canônica controlável é $A_c=\begin{pmatrix}0&1&\cdots&0\\\vdots&\ddots&\ddots&\vdots\\0&\cdots&0&1\\-a_0&-a_1&\cdots&-a_{n-1}\end{pmatrix}$ com $B_c=[0,\cdots,0,1]^T$. Seu traço é igual a $-a_{n-1}$, seu determinante é igual a $(-1)^n a_0$ e seu polinômio característico tem os coeficientes originais.

## Invariância do polinômio característico por similaridade

Como $sI-\tilde{A}=T^{-1}(sI-A)T$ e os determinantes se multiplicam, $\det(sI-\tilde{A})=\det(T^{-1})\det(sI-A)\det(T)=\det(sI-A)$. Consequentemente, o traço e o determinante são invariantes por similaridade. Para qualquer matriz $2\times2$ com traço $\tau$ e determinante $\delta$, os autovalores satisfazem $\lambda_1+\lambda_2=\tau$ e $\lambda_1\lambda_2=\delta$, de modo que $\operatorname{tr}(A^2)=\lambda_1^2+\lambda_2^2=\tau^2-2\delta$ também é invariante por similaridade.

## Invariantes de traço e determinante a partir das entradas

Para $A=\begin{pmatrix}a&b\\c&d\end{pmatrix}$, o traço é $a+d$ e o determinante é $ad-bc$. O polinômio característico é $s^2-(a+d)s+(ad-bc)$, de modo que o coeficiente de $s$ é $-(a+d)$. Calcular esses invariantes a partir das entradas dispensa um solucionador de autovalores e revela imediatamente a instabilidade se todos os coeficientes não forem compatíveis em sinal com os critérios de Hurwitz. O coeficiente de $s$ não pode mudar sob nenhuma mudança de coordenadas invertível.

## Matriz companheira canônica controlável

Na forma canônica controlável, a última linha contém os negativos dos coeficientes do polinômio. Para um polinômio de terceiro grau $s^3+a_2s^2+a_1s+a_0$, a matriz companheira tem entradas diagonais 0, 0 e $-a_2$, pois o coeficiente de $s^2$ aparece na última posição diagonal. Seu traço é, portanto, $-a_2$, seu determinante é $-a_0$ e seu polinômio característico reproduz os coeficientes por construção. Mudar as coordenadas de estado de uma realização controlável arbitrária para essa forma preserva a função de transferência.

## Dedução

$\det(sI-T^{-1}AT)=\det(T^{-1}(sI-A)T)=\det(T^{-1})\det(sI-A)\det(T)=\det(sI-A)$. Expandir o determinante de uma matriz $2\times2$ dá $s^2-(a+d)s+(ad-bc)$, identificando o traço e o determinante. Para a matriz companheira, expanda $\det(sI-A_c)$ ao longo da última linha ou use a identidade padrão do determinante da matriz companheira para recuperar $s^n+a_{n-1}s^{n-1}+\cdots+a_0$. A transposta da matriz companheira dá a forma canônica observável, com os coeficientes colocados na última coluna.

## Exemplo resolvido

Para $A=\begin{pmatrix}2&1\\3&4\end{pmatrix}$, o traço é $2+4=6$, o determinante é $2\times4-1\times3=5$ e $\operatorname{tr}(A^2)=6^2-2\times5=36-10=26$. O coeficiente de $s$ em $\det(sI-A)$ é $-6$. Para o polinômio de terceiro grau $s^3+5s^2-2s+3$, a matriz companheira controlável tem traço $-5$ e determinante $-3$.

## Contraexemplo

Transformações de similaridade preservam autovalores, traço e determinante, mas não toda propriedade da matriz nem cada entrada individual. A matriz $A=\begin{pmatrix}1&1\\0&2\end{pmatrix}$ é semelhante à matriz diagonal $\operatorname{diag}(1,2)$ porque ambas têm autovalores um e dois, mas as entradas e as normas das duas matrizes diferem. Além disso, uma similaridade geral não ortogonal não preserva a simetria nem a positividade definida de uma matriz de estado, de modo que essas propriedades não devem ser presumidas invariantes.

### Erro comum

Um erro comum é supor que matrizes semelhantes compartilham entradas ou somas individuais de linhas, em vez de invariantes como traço, determinante e polinômio característico. Outro é esquecer os sinais de menos na última linha da forma canônica controlável e colocar $+a_0$ em vez de $-a_0$. Por fim, nem toda matriz é diagonalizável; autovalores repetidos podem exigir uma forma de Jordan em vez de autovetores distintos.

## Conceitos relacionados

Esta aula se apoia em Modelos em espaço de estados e resposta pela exponencial de matriz e em Posto de matriz. Ela prepara o Teste de posto de controlabilidade de Kalman e gramiano, o Teste de posto de observabilidade e dualidade e a Realimentação de estados e alocação de polos de Ackermann.
