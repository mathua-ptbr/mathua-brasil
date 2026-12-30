# Restrições cinemáticas e graus de liberdade

Partículas em mecanismos reais raramente vagam livremente pelo espaço tridimensional: uma conta permanece em um arame, dois blocos unidos por um fio esticado se movem em sincronia e os átomos de um corpo rígido mantêm distâncias mútuas fixas. Cada restrição geométrica elimina formas independentes de o sistema se mover e gera uma relação de restrição que liga posições, velocidades e acelerações. Contar os graus de liberdade restantes e derivar as equações de restrição prepara tanto os problemas newtonianos de polias quanto as coordenadas generalizadas da mecânica lagrangiana.

## Definição

Um sistema de $N$ partículas pontuais no espaço euclidiano $d$-dimensional ($d \in \{1, 2, 3\}$) começa com $dN$ coordenadas cartesianas irrestritas (cada uma com dimensão $[L]$). Uma restrição holonômica é uma equação algébrica da forma $f_j(\mathbf{r}_1, \dots, \mathbf{r}_N, t) = 0$ para $j = 1, \dots, m$. Quando as $m$ restrições holonômicas são independentes (sua matriz jacobiana tem posto linha completo $m$), o número de graus de liberdade de configuração é
$$n = dN - m.$$
Uma restrição é escleronômica se $\partial f_j/\partial t = 0$ (independente do tempo) e reonômica se $t$ aparece explicitamente. Restrições não holonômicas assumem forma diferencial não integrável ou desigualdades (como uma partícula apoiada sobre uma esfera $r \ge R$ que pode se desprender).

## Restrições holonômicas e contagem de graus de liberdade

Para $N$ partículas em 3D unidas por $m$ hastes rígidas sem massa de comprimentos fixos, cada relação de distância independente $\|\mathbf{r}_a - \mathbf{r}_b\|^2 = \ell_{ab}^2$ subtrai um grau de liberdade. Um corpo rígido de $N \ge 3$ partículas não colineares em 3D tem exatamente $n = 6$ graus de liberdade (três coordenadas de translação de um ponto mais três ângulos de orientação), pois fixar as distâncias mútuas de três pontos não colineares já fixa todo o referencial rígido do corpo ($3(3) - 3 = 6$ e cada partícula adicional acrescenta 3 coordenadas e 3 restrições de distância).

## Derivar restrições para vínculos de velocidade e aceleração

Derivar uma restrição escleronômica $f(\mathbf{r}_1, \dots, \mathbf{r}_N) = 0$ uma vez em relação ao tempo liga as velocidades, e derivar duas vezes liga as acelerações. Para uma corda inextensível de comprimento constante $L$ passando por polias, escrevendo $L$ como combinação linear dos comprimentos dos segmentos,
$$c_1 x_1 + c_2 x_2 + \dots + c_k x_k = L_{\text{eff}},$$
obtém-se imediatamente $c_1 v_1 + c_2 v_2 + \dots + c_k v_k = 0$ e $c_1 a_1 + c_2 a_2 + \dots + c_k a_k = 0$.

## Restrições de rolamento e no nível da velocidade

Uma roda de raio $R$ rolando sem deslizar ao longo de uma reta tem velocidade nula no ponto de contato instantâneo, o que fornece a restrição de velocidade $v_{\text{cm}} = R\omega$ (e $a_{\text{cm}} = R\alpha$). Em uma dimensão, isso se integra à relação holonômica $x_{\text{cm}} - R\theta = \text{const}$, reduzindo um disco de duas coordenadas $(x, \theta)$ a $n = 1$ grau de liberdade. Em contrapartida, uma esfera rolando sem deslizar sobre um plano horizontal tem 5 coordenadas de configuração $(x, y, \text{três ângulos})$ e 2 restrições de velocidade de não deslizamento não integráveis, resultando em um sistema não holonômico clássico.

## Dedução

Considere um guincho de polia dupla em que uma corda de comprimento total fixo $L$ parte de uma âncora no teto, desce contornando uma polia móvel que sustenta a massa $B$ a uma profundidade $y_B$, sobe por uma polia fixa e se conecta à massa $A$ a uma profundidade $y_A$ ($y$ positivo para baixo a partir do teto). Desprezando os comprimentos constantes de enrolamento em torno dos aros das polias, o comprimento da corda satisfaz
$$y_A + 2y_B = L_{\text{eff}}.$$
Como a corda é inextensível ($dL_{\text{eff}}/dt = 0$), derivar uma vez dá $\dot{y}_A + 2\dot{y}_B = 0 \implies v_A = -2v_B$. Derivar uma segunda vez dá $\ddot{y}_A + 2\ddot{y}_B = 0 \implies a_A = -2a_B$. A vantagem mecânica cinemática de 2 surge puramente da geometria, independentemente das massas ou do atrito.

## Exemplo resolvido

Considere $N = 4$ contas no espaço 3D, em que a conta 1 está fixada a uma esfera fixa de raio $R$, as contas 1 e 2 estão unidas por uma haste rígida, as contas 2 e 3 estão unidas por uma haste rígida e as contas 3 e 4 estão unidas por uma haste rígida (uma cadeia aberta sem triângulos fechados). Conte os graus de liberdade. Além disso, para um sistema de polias que obedece a $2y_1 + 3y_2 = L_{\text{eff}}$, encontre a aceleração $a_1$ quando $a_2 = 4\text{ m/s}^2$.

Para as contas, o espaço 3D irrestrito fornece $3N = 3(4) = 12$ coordenadas. A superfície esférica acrescenta 1 restrição independente e as 3 hastes não redundantes acrescentam mais 3, resultando em $m = 4$ restrições holonômicas independentes e $n = 12 - 4 = 8$ graus de liberdade. Para a corda da polia, derivar $2y_1 + 3y_2 = L_{\text{eff}}$ duas vezes fornece $2a_1 + 3a_2 = 0$, logo
$$a_1 = -\frac{3}{2}a_2 = -\frac{3}{2}(4\text{ m/s}^2) = -6\text{ m/s}^2.$$
O sinal negativo significa que a massa 1 acelera para cima a $6\text{ m/s}^2$ enquanto a massa 2 acelera para baixo a $4\text{ m/s}^2$.

## Casos limites e validade

Quando $m = 0$ (sem restrições), $n = dN$ recupera partículas livres. Se uma restrição redundante é adicionada (por exemplo, uma quarta haste cujo comprimento já está fixado por três hastes em um tetraedro rígido), o posto da jacobiana não aumenta e $n$ permanece inalterado. As restrições de corda deixam de valer imediatamente se a tração cai a zero e a corda fica frouxa, transformando a igualdade $c_1 y_1 + c_2 y_2 = L_{\text{eff}}$ em uma desigualdade $\le L_{\text{eff}}$.

### Erro comum

Os estudantes frequentemente subtraem o número bruto de equações de restrição sem verificar se as equações são independentes, ou contam uma haste colinear de três contas como tendo 6 graus de liberdade, como um corpo rígido 3D. Três partículas colineares têm apenas 5 graus de liberdade, pois a rotação em torno do eixo da haste não move nenhuma massa pontual.

## Conceitos relacionados

Esta aula se baseia em Aceleração em coordenadas polares e cilíndricas e Posto de uma matriz. Ela dá suporte direto a Máquinas de Atwood e dinâmica com restrições e Coordenadas generalizadas e trabalho virtual.
