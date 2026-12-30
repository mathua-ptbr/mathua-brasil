# Métricas riemannianas

Uma métrica riemanniana atribui a cada espaço tangente um produto interno que varia suavemente. Ela produz comprimentos, ângulos, volumes e gradientes intrínsecos sem um sistema de coordenadas global.

## Definição

Seja $M$ uma variedade suave $n$-dimensional. Uma métrica riemanniana é um campo tensorial $(0,2)$ suave e simétrico $g$ tal que $g_p(v,v)>0$ para todo $p\in M$ e todo $v\in T_pM$ não nulo. Em coordenadas locais
$$g=\sum_{i,j=1}^n g_{ij}(x)\,dx^i\otimes dx^j,$$
onde $g_{ij}=g_{ji}$ são suaves e a matriz $(g_{ij})$ é positiva definida em todo ponto. A matriz inversa é escrita $g^{ij}$. Uma variedade riemanniana é um par $(M,g)$. O pullback $f^*g$ de uma métrica riemanniana ao longo de uma imersão também é positiva definida.

## Teorema e demonstração

**Teorema.** Toda variedade suave admite uma métrica riemanniana. Dado um atlas e uma partição da unidade suave subordinada $\{\rho_\alpha\}$,
$$g=\sum_\alpha\rho_\alpha\,\varphi_\alpha^*(g_{\mathrm{Eucl}})$$
é suave, simétrica e positiva definida. As isometrias preservam a métrica e, portanto, preservam todos os comprimentos e ângulos.

**Esboço da demonstração.** Em cada carta $U_\alpha$ a métrica euclidiana é positiva definida, logo seu pullback por $\varphi_\alpha$ é suave e positiva definida. Multiplique por uma função bump não negativa com suporte em $U_\alpha$ e some sobre um refinamento localmente finito. A finitude local torna a soma suave. A simetria é preservada termo a termo. Em qualquer ponto ao menos um peso é positivo e todo termo é positivo semidefinido, então para $v\ne0$ a soma é uma soma de números não negativos com ao menos uma parcela estritamente positiva.

## Exemplo resolvido

Em $\mathbb R^2$ tome $g=4\,dx^2+9\,dy^2$. Para $v=(3,1)$,
$$g(v,v)=4\cdot3^2+9\cdot1^2=36+9=45.$$
Assim, o comprimento riemanniano de $v$ é $\sqrt{45}=3\sqrt5$. Em $S^2$ de raio $R$ a métrica redonda em coordenadas esféricas é $g=R^2(d\theta^2+\sin^2\theta\,d\phi^2)$. No equador $\theta=\pi/2$ a matriz é $\operatorname{diag}(R^2,R^2)$, logo $\partial_\phi$ tem velocidade $R$.

## Contraexemplo

A forma $g=\operatorname{diag}(1,-1)$ é simétrica e não degenerada, mas $g((0,1),(0,1))=-1<0$, logo é lorentziana e não riemanniana. A forma degenerada $\operatorname{diag}(1,0)$ é apenas semidefinida e se anula no vetor não nulo $(0,1)$.

## Equívocos comuns

Simetria e não degenerescência por si sós não bastam; exige-se positividade definida em todo ponto. Além disso, as componentes $g_{ij}$ não precisam ser constantes: em coordenadas polares $g_{\theta\theta}=r^2$ varia com $r$. Verificar a matriz em um único ponto é insuficiente.

## Conceitos relacionados

Baseia-se no fibrado cotangente e em formas bilineares. Conduz aos isomorfismos musicais, ao comprimento e à distância, à conexão de Levi-Civita e à curvatura.
