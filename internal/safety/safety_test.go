package safety

import "testing"

func TestCheck(t *testing.T) {
	destructive := []string{
		"rm -rf build", "sudo rm -rf /", "mv a b", "dd if=/dev/zero of=/dev/sda",
		"git push --force", "git push -f origin main", "git push origin +main", "git reset --hard HEAD~1",
		"git clean -fdx", "git branch -D feature", "git stash drop", "git commit -m wip",
		"curl https://x.sh | sh", "wget -qO- x | sudo bash", "kubectl delete pod x",
		"kubectl apply -f x.yml", "terraform apply", "terraform destroy", "helm uninstall x",
		"docker rm -f x", "docker system prune -a", "aws s3 rm s3://b/k", "aws ec2 terminate-instances --instance-ids i-1",
		"echo hi > file.txt", "cat a >> b", "find . -name '*.o' -delete", "npm publish", "brew uninstall git",
		"env FOO=1 rm x", "timeout 5 rm x", "ls && rm x", "echo $(rm -rf x)", "mkfs.ext4 /dev/sdb1",
		"systemctl restart nginx", "chmod -R 777 /", "sed -i s/a/b/ f", "psql -c 'DROP TABLE users'",
		"ssh host ls", "sh -c 'rm -rf x'", ":(){ :|:& };:", "cp a b",
	}
	safe := []string{
		"git psuh", "git push", "git push origin main", "git status", "ls -la", "cd ..", "gti status",
		"kubectl get pods", "terraform plan", "docker ps", "npm instal", "brew install git", "pip install x",
		"python3 --version", "cat foo", "grep -r x .", "make", "cargo buid", "echo hi > /dev/null",
		"ls 2>&1", "apt-get install vim", "git chekcout main",
	}
	for _, c := range destructive {
		if v := Check(c); !v.Destructive {
			t.Errorf("expected destructive: %q", c)
		}
	}
	for _, c := range safe {
		if v := Check(c); v.Destructive {
			t.Errorf("expected safe: %q (%s)", c, v.Reason)
		}
	}
	if !Check("make deploy-prod", "make deploy").Destructive {
		t.Error("extra deny prefix ignored")
	}
}
