# Interconexões LTI em série, paralelo e realimentação

Diagramas de blocos compõem subsistemas LTI em sistemas maiores por meio de conexões em série, paralelo e realimentação. Cada interconexão tem uma regra algébrica no domínio da função de transferência. A realimentação introduz um denominador que depende do ganho de malha e pode remodelar polos, largura de banda e resposta a perturbações.

## Definição

Sejam blocos LTI com funções de transferência $G_i(s)$ sob condições iniciais nulas. Uma conexão em série de $G_2$ após $G_1$ tem função de transferência $G_1G_2$. Uma conexão em paralelo com saídas somadas tem função de transferência $G_1+G_2$. Em uma malha de realimentação negativa unitária com caminho direto $G$ e caminho de realimentação $H$, o erro é $e=r-Hy$ e a saída é $y=Ge$, o que dá a função de transferência de malha fechada $T=G/(1+GH)$, desde que $1+GH$ não seja identicamente nulo. A função de transferência de sensibilidade é $S=1/(1+GH)$.

## Regras de série e paralelo

A conexão em série multiplica os ganhos: uma entrada de amplitude $C$ passando por $H_1$ e depois por $H_2$ produz $CH_1H_2$. A conexão em paralelo soma as saídas dos blocos excitados pela mesma entrada, dando $C(H_1+H_2)$. Essas regras valem para blocos LTI porque a convolução e a multiplicação de funções de transferência são associativas e distributivas. Os sinais dos ganhos individuais são carregados ao longo da álgebra.

## Malha fechada com realimentação negativa

Em uma malha de realimentação negativa, o sinal de realimentação é subtraído da referência, o que resulta em $T=G/(1+GH)$. Quando $GH$ é grande e positivo, $T$ se aproxima de $1/H$ em vez de crescer com $G$. Uma perturbação que entra na entrada da planta passa para a saída por meio de $G/(1+GH)$, o que mostra como a realimentação atenua perturbações enquanto preserva o ganho de referência próximo da unidade.

## Cancelamento e boa colocação

A fórmula de realimentação exige que o denominador $1+GH$ seja não nulo na frequência ou no ponto de operação de interesse. Em uma frequência em que $GH=-1$, a malha tem um polo no eixo imaginário ou na origem da equação de malha, e o ganho de malha fechada é indefinido. O cancelamento algébrico de um par polo-zero entre $G$ e $H$ é válido para funções de transferência de entrada-saída somente quando a estabilidade interna é verificada separadamente.

## Dedução

Para a conexão em série, alimente a saída do primeiro bloco na entrada do segundo: $Y_1=G_1U$ e $Y=G_2Y_1=G_2G_1U$. Para a conexão em paralelo, some as saídas dos ramos $Y=G_1U+G_2U=(G_1+G_2)U$. Para a realimentação negativa, escreva $E=R-HY$ e $Y=GE$. Substitua a primeira equação na segunda para obter $Y=G(R-HY)$, logo $Y(1+GH)=GR$ e $T=Y/R=G/(1+GH)$.

## Exemplo resolvido

Blocos em série com ganhos $H_1=3$ e $H_2=-4$ excitados por uma entrada 5 dão saída $5\times3\times(-4)=-60$. Blocos em paralelo com ganhos $H_1=7$ e $H_2=-2$ excitados por uma entrada 4 dão $4(7-2)=20$. Uma malha de realimentação negativa com $G=20$ e $H=3$ tem ganho de malha fechada $20/(1+60)=20/61\approx0,33$.

## Contraexemplo

É tentador aplicar a regra de série a uma malha de realimentação multiplicando $G$ e $H$. Para $G=20$ e $H=3$, o produto é 60, enquanto o ganho real de malha fechada é $20/61\approx0,328$. A realimentação não coloca os blocos em série; o caminho de retorno subtrai uma fração da saída da entrada e altera o denominador.

### Erro comum

Os erros mais frequentes são usar $1-GH$ em vez de $1+GH$ para realimentação negativa, esquecer o sinal de um ganho negativo de bloco e aplicar a soma em paralelo a blocos que na verdade compartilham um caminho de realimentação. Verifique também que o ponto de soma está bem colocado: um laço algébrico com atraso zero e ganho de malha unitário não tem solução finita.

## Conceitos relacionados

Esta aula se apoia em Linearidade, invariância no tempo e memória. Ela prepara Realimentação de malha fechada, sensibilidade e rejeição de perturbações, Critério algébrico de estabilidade de Routh-Hurwitz e Regras e assíntotas do lugar das raízes de Evans.
