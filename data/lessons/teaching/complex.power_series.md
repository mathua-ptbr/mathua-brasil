# Séries de potências e raio de convergência

**Série de potências:** Uma função $f$ analítica em $z_0$ se expande como $\sum a_n(z-z_0)^n$ convergindo no disco até a singularidade mais próxima. O raio vem da fórmula de Hadamard $1/R=\limsup |a_n|^{1/n}$; dentro do disco a série se diferencia termo a termo.

## Resolvido: raio de um sobre um menos z

Encontre o raio de $\sum z^n$ em 0:
1. Some a série geométrica: ela é igual a $1/(1-z)$ para $|z| < 1$.
2. Localize a singularidade mais próxima: um polo em $z=1$, a distância 1 de 0.
3. Leia o raio: $R=1$, e a série diverge para $|z| > 1$.

Assim, o raio é a distância até a singularidade mais próxima: a série converge exatamente até atingir a primeira obstrução.

## Resolvido: e elevado a z tem raio infinito

Encontre o raio de $\sum z^n/n!$ em 0:
1. Aplique o teste da razão: $|a_{n+1}/a_n|=1/(n+1)$, tendendo a 0.
2. Leia o raio: $R=\infty$.
3. Compare com a função: $e^z$ é inteira, sem nenhuma singularidade finita para interromper.

Assim, funções inteiras têm séries de Taylor convergentes em toda parte; raio finito sempre sinaliza uma singularidade oculta exatamente a essa distância.

## Resolvido: diferenciando a série geométrica

Diferencie $\sum z^n=1/(1-z)$ termo a termo para $|z| < 1$:
1. Diferencie dentro do somatório: $\sum n z^{n-1}$ para $n \ge 1$.
2. Diferencie a soma: a derivada de $1/(1-z)$ é $1/(1-z)^2$.
3. Iguale: $\sum n z^{n-1}=1/(1-z)^2$ no mesmo disco.

Assim, a convergência uniforme em discos menores justifica a diferenciação termo a termo; a continuação analítica então estende identidades como essa para além do disco original, por meio de discos sobrepostos.
