# Geodésicas em variedades riemannianas

Geodésicas são curvas com aceleração nula na conexão de Levi-Civita. Localmente, elas minimizam o comprimento e são regidas por uma EDO de segunda ordem.

## Definição

Seja $\gamma:I\to M$ uma curva suave em uma variedade riemanniana. Ela é uma geodésica se sua velocidade é paralela ao longo de si mesma,
$$\nabla_{\gamma'}\gamma'=0.$$
Em coordenadas locais, isso é a equação da geodésica
$$\frac{d^2\gamma^k}{dt^2}+\sum_{i,j}\Gamma^k_{ij}\frac{d\gamma^i}{dt}\frac{d\gamma^j}{dt}=0.$$
Uma parametrização afim tem velocidade constante, pois $\frac d{dt}g(\gamma',\gamma')=2g(\nabla_{\gamma'}\gamma',\gamma')=0$. Uma curva é um segmento geodésico se é uma geodésica e minimiza o comprimento entre pontos próximos.

## Teorema e demonstração

**Teorema.** Toda condição inicial $(p,v)\in TM$ determina uma única geodésica maximal $\gamma_v$ com $\gamma_v(0)=p$ e $\gamma_v'(0)=v$. Uma geodésica de velocidade unitária minimiza localmente o comprimento: para cada $p$ existe uma vizinhança normal $U$ tal que todo segmento geodésico dentro de $U$ é a única curva que minimiza o comprimento entre seus extremos. Toda geodésica tem velocidade constante proporcional ao seu parâmetro afim.

**Esboço da demonstração.** A equação da geodésica é um sistema explícito de segunda ordem de $n$ EDOs com coeficientes suaves $\Gamma^k_{ij}$ em uma carta coordenada. Picard-Lindelöf garante existência e unicidade em um intervalo de tempo maximal. A velocidade constante decorre da compatibilidade com a métrica: $\frac d{dt}g(\gamma',\gamma')=2g(\nabla_{\gamma'}\gamma',\gamma')=0$. Para a minimização local, escolha coordenadas normais em $p$; em uma pequena bola geodésica, o lema de Gauss mostra que as geodésicas radiais são estacionárias para o comprimento e que a função distância ao quadrado é estritamente convexa ao longo de curvas não radiais, de modo que as geodésicas radiais minimizam de forma única.

## Exemplo resolvido

Em uma esfera redonda de raio $R$, as geodésicas são os grandes círculos percorridos com velocidade constante. Um grande círculo completo tem comprimento $2\pi R$, então um semicírculo que une pontos antípodas tem comprimento $\pi R$. Para $R=2$, o comprimento do semicírculo é $2\pi$. No plano euclidiano em coordenadas polares, uma geodésica tem momento angular conservado $h=r^2\dot\theta$; para $r=3$ e $\dot\theta=2$, isso é $h=9\cdot2=18$.

## Contraexemplo

Um paralelo em $S^2$ diferente do equador não é uma geodésica. Seu vetor tangente tem curvatura geodésica não nula, então $\nabla_{\gamma'}\gamma'$ não se anula; sua aceleração em $\mathbb R^3$ tem uma componente tangente à esfera apontando para o polo. Além disso, um grande círculo maior que um semicírculo não minimiza globalmente o comprimento, embora seja uma geodésica.

## Erros comuns

Geodésicas não precisam minimizar globalmente o comprimento; na esfera, o arco mais longo entre dois pontos não antípodas é uma geodésica, mas não minimiza. Além disso, retas coordenadas em coordenadas curvilíneas não são automaticamente geodésicas; a equação da geodésica inclui os termos de Christoffel.

## Conceitos relacionados

Baseia-se no transporte paralelo. Conduz à aplicação exponencial, às coordenadas normais e à equação de Jacobi.
