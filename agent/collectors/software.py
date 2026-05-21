import platform
import subprocess
import json

def get_software_list():
    """Fast Registry-based Software Scan"""
    software = []
    if platform.system() == "Windows":
        try:
            cmd = 'powershell "Get-ItemProperty HKLM:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\*, HKLM:\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\*, HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\* | Select-Object DisplayName, DisplayVersion, InstallLocation | ConvertTo-Json"'
            result = subprocess.run(cmd, capture_output=True, text=True, shell=True)
            if result.stdout:
                data = json.loads(result.stdout)
                if isinstance(data, dict): data = [data]
                for item in data:
                    if item.get("DisplayName"):
                        software.append({
                            "name": item["DisplayName"],
                            "version": item.get("DisplayVersion", "N/A"),
                            "install_path": item.get("InstallLocation", "N/A")
                        })
        except:
            pass
    return software
