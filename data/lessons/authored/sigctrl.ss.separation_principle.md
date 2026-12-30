# Realimentação de saída e o princípio da separação

O princípio da separação afirma que, para uma planta linear controlável e observável, um controlador por realimentação de estados e um observador de estados podem ser projetados de forma independente e depois combinados sem alterar nenhum dos dois conjuntos de autovalores. A realimentação de saída usando o estado estimado tem, portanto, espectro de malha fechada igual à união dos autovalores do controlador e do observador. Esse resultado sustenta o controle LQG e justifica o projeto modular de controladores.

## Definição

Considere uma planta $\dot{x}=Ax+Bu$, $y=Cx$ com lei de realimentação de estados $u=-K\hat{x}+r$ e observador de ordem completa $\dot{\hat{x}}=A\hat{x}+Bu+L(y-C\hat{x})$. Seja $e=x-\hat{x}$ o erro de estimação. Nas coordenadas $(x,e)$, a dinâmica combinada de malha fechada é bloco diagonal com blocos $A-BK$ e $A-LC$: $\dot{x}=(A-BK)x+BKe+Br$ e $\dot{e}=(A-LC)e$. Logo, o polinômio característico combinado é $\det(sI-(A-BK))\det(sI-(A-LC))$ e os autovalores combinados são a união dos autovalores do controlador com os autovalores do observador. O princípio da separação exige que a planta seja controlável para a alocação arbitrária de polos por realimentação de estados e observável para a alocação arbitrária de polos do observador.

## O espectro combinado é uma união

Como a matriz do sistema $(x,e)$ é bloco triangular superior com blocos diagonais $A-BK$ e $A-LC$, seu determinante fatora-se como o produto dos determinantes dos dois blocos. Portanto, os polos do controlador e os polos do observador somam-se sem interação: alocar autovalores do controlador em $-2$ e $-5$ e autovalores do observador em $-8$ e $-10$ produz quatro autovalores de malha fechada nessas quatro posições. A soma de todos os autovalores é igual à soma dos polos do controlador mais os polos do observador.

## Margem mínima de decaimento

A taxa de acomodação assintótica do sistema combinado de realimentação de saída é limitada pelo autovalor mais lento entre a união dos espectros do controlador e do observador. Sua distância ao eixo imaginário é o mínimo das taxas de decaimento de todos os polos. Para tornar a dinâmica do observador desprezível em relação à resposta da realimentação de estados, os projetistas costumam alocar os polos do observador várias vezes mais rápidos que os polos dominantes do controlador, o que aumenta a taxa mínima de decaimento, mas eleva a sensibilidade ao ruído.

## Termo constante do polinômio característico

Para um sistema combinado de quarta ordem com polos do controlador em $-p_1,-p_2$ e polos do observador em $-q_1,-q_2$, o polinômio característico combinado é $(s+p_1)(s+p_2)(s+q_1)(s+q_2)$. Seu termo constante é $p_1p_2q_1q_2$, o produto dos módulos dos polos, e seus coeficientes decorrem da expansão do produto. Se algum polo for zero, o termo constante se anula, sinalizando um modo de malha fechada na origem.

## Dedução

Escreva o observador na forma de erro: $\dot{\hat{x}}=A\hat{x}-BK\hat{x}+L(Cx-C\hat{x})+Br$. Substituindo $x=\hat{x}+e$ e $\dot{x}=Ax-BK\hat{x}+Br$ obtém-se $\dot{x}=(A-BK)x+BKe+Br$, enquanto a subtração fornece $\dot{e}=(A-BK-BKe? )$ com cuidado: $\dot{e}=\dot{x}-\dot{\hat{x}}=Ax-BKx+L C e? $ Usando $\dot{\hat{x}}=A\hat{x}+Bu+L(y-C\hat{x})=A\hat{x}-BK\hat{x}+L C e+Br$ e $\dot{x}=Ax-BK\hat{x}+Br$ obtém-se $\dot{e}=A(x-\hat{x})-L C e=(A-LC)e$. Na forma de matriz em blocos, a matriz do sistema é $\begin{pmatrix}A-BK&BK\\0&A-LC\end{pmatrix}$, que é bloco triangular superior, de modo que seu polinômio característico é o produto dos polinômios característicos dos blocos diagonais.

## Exemplo resolvido

Se a realimentação de estados aloca polos em $-2$ e $-5$ e um observador aloca polos do erro de estimação em $-8$ e $-10$, o espectro combinado de malha fechada é $\{-2,-5,-8,-10\}$. A soma dos quatro autovalores é $-2-5-8-10=-25$. A taxa mínima de decaimento é 2 por segundo, e o termo constante do polinômio característico combinado é $2\times5\times8\times10=800$.

## Contraexemplo

O princípio da separação é frequentemente tomado como garantia de desempenho mesmo com saturação não linear do atuador. Se o erro começa grande, a estimativa do observador pode exigir uma ação de controle além dos limites do atuador; embora a dinâmica do estimador seja separada no modelo linear sem saturação, a saturação acopla os estados do controlador e do observador e pode causar picos elevados e windup. A dedução em blocos diagonais baseia-se na equação linear $u=-K\hat{x}$ sendo aplicada sem limitação, de modo que a separação limpa pode falhar no sistema físico saturado.

### Erro comum

Um erro frequente é pensar que os polos do observador alteram o ganho de realimentação de estados $K$ ou que o projeto do controlador altera a dinâmica do observador $A-LC$; no projeto por separação linear, ambos são independentes. Outro erro é esquecer os pré-requisitos de controlabilidade e observabilidade: se existir um modo instável não controlável, nem $K$ nem $L$ podem estabilizá-lo por realimentação de saída. Por fim, não confunda a separação dos espectros com robustez a erros de modelo e dinâmicas não modeladas.

## Conceitos relacionados

Esta aula baseia-se em Realimentação de estados e alocação de polos de Ackermann e Observadores de estados de Luenberger e erro de estimação. Ela prepara para filtragem de Kalman-Bucy, LQG e robustez H-infinito.
